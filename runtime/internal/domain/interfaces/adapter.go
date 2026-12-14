package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// AdapterRepository loads the harness adapters of the plugin.
type AdapterRepository interface {
	// Load returns the adapter of one harness.
	Load(ctx context.Context, harness string) (entities.Adapter, error)
	// List returns every adapter, ordered by harness.
	List(ctx context.Context) ([]entities.Adapter, error)
}

// AdapterTemplateRenderer renders one template of the plugin with the values of a package.
type AdapterTemplateRenderer interface {
	Render(ctx context.Context, templatePath string, values entities.AdapterTemplateContext) ([]byte, error)
}

// AdapterProtocol reads the payload of a harness hook and writes the answer the harness expects.
type AdapterProtocol interface {
	// Read extracts what the guards need from the payload. The raw payload goes no further.
	Read(event entities.AdapterEvent, payload []byte) (entities.AdapterHookInput, error)
	// Answer turns a verdict into the output and the exit code of the hook process.
	Answer(event entities.AdapterEvent, verdict entities.AdapterHookVerdict) entities.AdapterHookAnswer
}

// AdapterProtocolRegistry finds the protocol an adapter names.
type AdapterProtocolRegistry interface {
	Protocol(identifier string) (AdapterProtocol, bool)
}

// AdapterDeploymentStore reads and writes the files of a deployment under one base directory.
// No path can leave the base directory.
type AdapterDeploymentStore interface {
	// Read returns a file with its content and its mode, and whether it exists.
	Read(ctx context.Context, base string, path string) (entities.AdapterFile, bool, error)
	// Write replaces a file and creates missing directories.
	Write(ctx context.Context, base string, file entities.AdapterFile) error
	// Remove deletes a file and the directories it leaves empty.
	Remove(ctx context.Context, base string, path string) error
}

// AdapterProjectLocator finds the project a harness event belongs to.
type AdapterProjectLocator interface {
	// Locate returns the project root for a directory named by the payload, or by the
	// environment of the harness when the payload names none. Empty when nothing is known.
	Locate(directory string) string
}
