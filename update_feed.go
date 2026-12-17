package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
	"golang.org/x/mod/semver"
)

//go:embed packaging/zockrad.asc
var releaseKey []byte

const updateSite = "https://zockrad.github.io/Zockrad/"
const updateAssets = "https://github.com/Zockrad/Zockrad/releases/download/"
const maxUpdateBytes = 192 << 20

var releaseNumber = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-alpha\.[0-9]+)?$`)
var releaseHTTP = &http.Client{Timeout: 10 * time.Minute}

type releaseFile struct {
	Version, Name, Digest, Helper, Driver string
	Data, Signature                       []byte
}

func releaseChannel(v string) string {
	if !releaseNumber.MatchString(v) || !semver.IsValid("v"+v) {
		return ""
	}
	if semver.Prerelease("v"+v) != "" {
		return "alpha"
	}
	return "stable"
}

func signedRelease(data, sig []byte, channel, system, arch string) (releaseFile, error) {
	keys, err := openpgp.ReadArmoredKeyRing(bytes.NewReader(releaseKey))
	if err != nil {
		return releaseFile{}, err
	}
	if _, err = openpgp.CheckArmoredDetachedSignature(keys, bytes.NewReader(data), bytes.NewReader(sig), nil); err != nil {
		return releaseFile{}, fmt.Errorf("Updatesignatur ungültig: %w", err)
	}
	var feed struct {
		Version, Channel string
		SHA256, Helpers  map[string]string
	}
	if err = json.Unmarshal(data, &feed); err != nil {
		return releaseFile{}, err
	}
	if channel == "" || feed.Channel != channel || releaseChannel(feed.Version) != channel {
		return releaseFile{}, errors.New("Unpassender Updatekanal")
	}
	name := fmt.Sprintf("zockrad-%s-%s-%s.zip", system, arch, feed.Version)
	digest := feed.SHA256[name]
	if !validID(digest) {
		return releaseFile{}, errors.New("Kein signiertes Paket für diese Plattform")
	}
	return releaseFile{feed.Version, name, digest, feed.Helpers[system+"-"+arch], feed.Helpers["wintun-"+arch], data, sig}, nil
}

func fetchUpdate(ctx context.Context, url string, w io.Writer, limit int64) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	res, err := releaseHTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Update-Server: %s", res.Status)
	}
	if res.ContentLength > limit {
		return errors.New("Update zu groß")
	}
	n, err := io.Copy(w, io.LimitReader(res.Body, limit+1))
	if err != nil {
		return err
	}
	if n > limit {
		return errors.New("Update zu groß")
	}
	return nil
}
func latestRelease(ctx context.Context, channel string) (releaseFile, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	var data, sig bytes.Buffer
	base := updateSite + channel + "/latest.json"
	if err := fetchUpdate(ctx, base, &data, 128<<10); err != nil {
		return releaseFile{}, err
	}
	if err := fetchUpdate(ctx, base+".asc", &sig, 16<<10); err != nil {
		return releaseFile{}, err
	}
	return signedRelease(data.Bytes(), sig.Bytes(), channel, runtime.GOOS, runtime.GOARCH)
}
func (r releaseFile) verify(f *os.File) error {
	if _, err := f.Seek(0, 0); err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, maxUpdateBytes+1))
	if err != nil {
		return err
	}
	if n > maxUpdateBytes || hex.EncodeToString(h.Sum(nil)) != r.Digest {
		return errors.New("Update-Prüfsumme stimmt nicht überein")
	}
	return nil
}
func (r releaseFile) download(ctx context.Context, dir string) (string, error) {
	f, err := os.CreateTemp(dir, ".zockrad-update-*.zip")
	if err != nil {
		return "", err
	}
	defer f.Close()
	err = fetchUpdate(ctx, updateAssets+"v"+r.Version+"/"+r.Name, f, maxUpdateBytes)
	if err == nil {
		err = r.verify(f)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
