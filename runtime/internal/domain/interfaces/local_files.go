package interfaces

import "context"

// LocalFileReader reads a file the user names explicitly on the command line.
type LocalFileReader interface {
	// Read returns the content of the file.
	Read(ctx context.Context, path string) ([]byte, error)
}
