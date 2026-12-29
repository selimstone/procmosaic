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
	if !info.Mode().IsRegular() {
		return model.FileMetadata{}, fmt.Errorf("path is not a regular file")
	}

	file, err := os.Open(path)
	if err != nil {
		return model.FileMetadata{}, err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return model.FileMetadata{}, fmt.Errorf("calculate SHA-256: %w", err)
	}

	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}

	return model.FileMetadata{
		Path:         absolute,
		Size:         info.Size(),
		SHA256:       hex.EncodeToString(hash.Sum(nil)),
		ModifiedTime: info.ModTime().UTC().Format(time.RFC3339Nano),
		Mode:         info.Mode().String(),
	}, nil
}
