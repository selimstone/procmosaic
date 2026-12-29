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
	pathInfo, err := os.Stat(path)
	if err != nil {
		return model.FileMetadata{}, err
	}
	if !pathInfo.Mode().IsRegular() {
		return model.FileMetadata{}, fmt.Errorf("path is not a regular file")
	}

	file, err := os.Open(path)
	if err != nil {
		return model.FileMetadata{}, err
	}
	defer file.Close()

	before, err := file.Stat()
	if err != nil {
		return model.FileMetadata{}, fmt.Errorf("inspect opened file: %w", err)
	}
	if !before.Mode().IsRegular() || !os.SameFile(pathInfo, before) {
		return model.FileMetadata{}, fmt.Errorf("file changed while it was being opened")
	}

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return model.FileMetadata{}, fmt.Errorf("calculate SHA-256: %w", err)
	}

	after, err := file.Stat()
	if err != nil {
		return model.FileMetadata{}, fmt.Errorf("verify inspected file: %w", err)
	}
	if before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return model.FileMetadata{}, fmt.Errorf("file changed while its SHA-256 hash was being calculated")
	}

	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}

	return model.FileMetadata{
		Path:         absolute,
		Size:         after.Size(),
		SHA256:       hex.EncodeToString(hash.Sum(nil)),
		ModifiedTime: after.ModTime().UTC().Format(time.RFC3339Nano),
		Mode:         after.Mode().String(),
	}, nil
}
