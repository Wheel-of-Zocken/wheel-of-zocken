package main

// Only an encrypted, signed UDP candidate crosses the public discovery
// directory. Never pass game packets, device names, network IDs, or the
// invitation itself to a directory. See github.com/pubky/pkarr/design/relays.md.
import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"time"

	"github.com/miekg/dns"
	"golang.org/x/crypto/chacha20poly1305"
)

var directories = []string{"https://pkarr.pubky.app", "https://pkarr.pubky.org"}
var zbase = base32.NewEncoding("ybndrfg8ejkmcpqxot1uwisza345h769").WithPadding(base32.NoPadding)
var errCandidate = errors.New("Ungültige Verbindungsadresse")

const introWindow = 3 * time.Minute

type introduction struct {
	signer ed25519.PrivateKey
	name   string
	secret []byte
}

func introKey(key, label string) []byte {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("zockrad-direct-v1/" + label))
	return mac.Sum(nil)
}
func newIntroduction(key string) introduction {
	signer := ed25519.NewKeyFromSeed(introKey(key, "signature"))
	return introduction{signer, zbase.EncodeToString(signer.Public().(ed25519.PublicKey)), introKey(key, "candidate")}
}

func signedText(ts int64, b []byte) []byte {
	return append(fmt.Appendf(nil, "3:seqi%de1:v%d:", ts, len(b)), b...)
}

func (i introduction) encode(addr netip.AddrPort, now time.Time) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(i.secret)
	if err != nil {
		return nil, err
	}
	nonce := randomBytes(aead.NonceSize())
	value := aead.Seal(nonce, nonce, []byte(addr.String()), []byte(i.name))
	msg := dns.Msg{MsgHdr: dns.MsgHdr{Response: true, Authoritative: true}, Answer: []dns.RR{
		&dns.TXT{Hdr: dns.RR_Header{Name: i.name + ".", Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 60}, Txt: []string{base64.RawStdEncoding.EncodeToString(value)}},
	}}
	b, err := msg.Pack()
	if err != nil {
		return nil, err
	}
	ts := now.UnixMicro()
	sig := ed25519.Sign(i.signer, signedText(ts, b))
	return append(binary.BigEndian.AppendUint64(sig, uint64(ts)), b...), nil
}

func (i introduction) decode(data []byte, now time.Time) (netip.AddrPort, error) {
	var zero netip.AddrPort
	if len(data) <= 72 || len(data) > 1072 {
		return zero, errCandidate
	}
	ts := int64(binary.BigEndian.Uint64(data[64:72]))
	age := now.Sub(time.UnixMicro(ts))
	if age < -time.Minute || age > introWindow || !ed25519.Verify(i.signer.Public().(ed25519.PublicKey), signedText(ts, data[72:]), data[:64]) {
		return zero, errCandidate
	}
	var m dns.Msg
	if m.Unpack(data[72:]) != nil || len(m.Answer) != 1 {
		return zero, errCandidate
	}
	txt, ok := m.Answer[0].(*dns.TXT)
	if !ok || len(txt.Txt) != 1 || txt.Hdr.Name != i.name+"." {
		return zero, errCandidate
	}
	raw, err := base64.RawStdEncoding.DecodeString(txt.Txt[0])
	if err != nil || len(raw) <= chacha20poly1305.NonceSizeX {
		return zero, errCandidate
	}
	aead, err := chacha20poly1305.NewX(i.secret)
	if err != nil {
		return zero, err
	}
	clear, err := aead.Open(nil, raw[:aead.NonceSize()], raw[aead.NonceSize():], []byte(i.name))
	if err != nil {
		return zero, errCandidate
	}
	addr, err := netip.ParseAddrPort(string(clear))
	if err != nil || !addr.Addr().Is4() || !internetEndpoint(addr.String()) {
		return zero, errCandidate
	}
	return addr, nil
}

// GET and PUT exchange at most one fixed-size DNS record. No redirects,
// no arbitrary destinations from the invitation and no proxying of data.
func (i introduction) exchange(ctx context.Context, base string, packet []byte) (netip.AddrPort, error) {
	var zero netip.AddrPort
	method := http.MethodGet
	if packet != nil {
		method = http.MethodPut
	}
	req, err := http.NewRequestWithContext(ctx, method, base+"/"+i.name, bytes.NewReader(packet))
	if err != nil {
		return zero, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Cache-Control", "no-cache")
	res, err := httpc.Do(req)
	if err != nil {
		return zero, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return zero, fmt.Errorf("PKARR HTTP %d", res.StatusCode)
	}
	if packet != nil {
		return zero, nil
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 1073))
	if err != nil {
		return zero, err
	}
	return i.decode(b, time.Now())
}
