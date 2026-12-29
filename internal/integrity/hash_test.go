package integrity

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.bin")
	data := []byte("procmosaic")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	meta, err := InspectFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if meta.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("hash mismatch: %s", meta.SHA256)
	}
	if meta.Size != int64(len(data)) {
		t.Fatalf("size mismatch: %d", meta.Size)
	}
	if !filepath.IsAbs(meta.Path) {
		t.Fatalf("expected absolute path, got %q", meta.Path)
	}
}

func TestInspectFileRejectsDirectories(t *testing.T) {
	dir := t.TempDir()
	if _, err := InspectFile(dir); err == nil {
		t.Fatal("expected directory to be rejected")
	}
}

func TestInspectFileRejectsMissingPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.bin")
	if _, err := InspectFile(path); err == nil {
		t.Fatal("expected missing file to return an error")
	}
}
