package integrity

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/selimstone/procmosaic/internal/model"
)

func InspectFile(path string) (model.FileMetadata, error) {
	info, err := os.Stat(path)
	if err != nil {
		return model.FileMetadata{}, err
	}
	if info.IsDir() {
		return model.FileMetadata{}, fmt.Errorf("path is a directory, not a file")
	}
	f, err := os.Open(path)
	if err != nil {
		return model.FileMetadata{}, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return model.FileMetadata{}, err
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}
	return model.FileMetadata{
		Path:         absolute,
		Size:         info.Size(),
		SHA256:       hex.EncodeToString(h.Sum(nil)),
		ModifiedTime: info.ModTime().UTC().Format(time.RFC3339Nano),
		Mode:         info.Mode().String(),
	}, nil
}
