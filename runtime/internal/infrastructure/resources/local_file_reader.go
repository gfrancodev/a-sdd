package resources

import (
	"context"
	"os"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

// OperatingSystemFileReader reads files named explicitly by the user.
type OperatingSystemFileReader struct{}

// NewOperatingSystemFileReader creates the reader.
func NewOperatingSystemFileReader() *OperatingSystemFileReader {
	return &OperatingSystemFileReader{}
}

// Read returns the content of the file.
func (r *OperatingSystemFileReader) Read(_ context.Context, path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err == nil {
		return content, nil
	}
	if os.IsNotExist(err) {
		return nil, domainerrors.Wrap(domainerrors.ResourceNotFound, err, path)
	}
	return nil, domainerrors.Wrap(domainerrors.ResourceUnreadable, err, path)
}
