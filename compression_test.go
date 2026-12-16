package main

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
	"testing/fstest"

	"github.com/klauspost/compress/zstd"
)

func TestZstandardGameFiles(t *testing.T) {
	store := t.TempDir()
	files := fstest.MapFS{
		"empty":                {},
		".woz-runtime/archive": {Data: []byte("bundled runtime")},
		"large":                {Data: randomBytes(chunkSize + 1024)},
	}
	p, err := pack(files, "", store)
	must(t, err)
	reader, err := newBlockReader(p, store)
	must(t, err)
	z, err := gameArchive(reader, reader.size)
	must(t, err)
	if len(z.File) != len(files) {
		t.Fatal("missing files")
	}
	for _, f := range z.File {
		if f.Method != zstd.ZipMethodWinZip {
			t.Fatal("unexpected compression method")
		}
		r, err := f.Open()
		must(t, err)
		data, err := io.ReadAll(r)
		must(t, err)
		must(t, r.Close())
		if !bytes.Equal(data, files[f.Name].Data) {
			t.Fatalf("incorrect contents of %s", f.Name)
		}
	}
}
func TestRejectOtherCompressionMethods(t *testing.T) {
	for _, method := range []uint16{zip.Deflate, zip.Store} {
		var buf bytes.Buffer
		writer := zip.NewWriter(&buf)
		w, err := writer.CreateHeader(&zip.FileHeader{Name: "file", Method: method})
		must(t, err)
		_, err = io.WriteString(w, "data")
		must(t, err)
		must(t, writer.Close())
		if _, err := gameArchive(bytes.NewReader(buf.Bytes()), int64(buf.Len())); err == nil {
			t.Fatalf("accepted method %d", method)
		}
	}
}
