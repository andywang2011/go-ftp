package ftp

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateRemotePath(t *testing.T) {
	if err := validateRemotePath("/ok/file.txt"); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"", "  ", "../etc/passwd", "/a/../b", "a/../../b", "foo..bar"} {
		if err := validateRemotePath(p); !errors.Is(err, ErrInvalidRemotePath) {
			t.Fatalf("%q: got %v", p, err)
		}
	}
}

func TestUploadRejectsDotDot(t *testing.T) {
	dir := t.TempDir()
	local := filepath.Join(dir, "in.bin")
	if err := os.WriteFile(local, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := &ftpClient{conn: newFakeFTPConn(), transferBuf: 32}
	if err := c.Upload(context.Background(), local, "../secret"); !errors.Is(err, ErrInvalidRemotePath) {
		t.Fatal(err)
	}
	if err := c.UploadReader(context.Background(), bytes.NewReader([]byte("x")), "/a/../b"); !errors.Is(err, ErrInvalidRemotePath) {
		t.Fatal(err)
	}
}

func TestDownloadRejectsDotDot(t *testing.T) {
	c := &ftpClient{conn: newFakeFTPConn(), transferBuf: 32}
	if err := c.Download(context.Background(), "../secret", filepath.Join(t.TempDir(), "out")); !errors.Is(err, ErrInvalidRemotePath) {
		t.Fatal(err)
	}
	if err := c.DownloadWriter(context.Background(), "/a/../b", &bytes.Buffer{}); !errors.Is(err, ErrInvalidRemotePath) {
		t.Fatal(err)
	}
}
