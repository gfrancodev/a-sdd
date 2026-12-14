package adapter

import (
	"context"
	stderrors "errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	deploymentDirectoryMode  = 0o755
	deploymentFileMode       = 0o644
	deploymentExecutableMode = 0o755
	executableBits           = 0o111
	currentDirectory         = "."
)

var deploymentModes = map[bool]fs.FileMode{false: deploymentFileMode, true: deploymentExecutableMode}

// DirectoryDeploymentStore reads and writes the files of a deployment. Every operation
// goes through os.Root, so no path can leave the base directory, not even through a
// symbolic link.
type DirectoryDeploymentStore struct{}

// NewDirectoryDeploymentStore creates the store.
func NewDirectoryDeploymentStore() DirectoryDeploymentStore { return DirectoryDeploymentStore{} }

// Read returns a file with its content and whether it is executable. A missing base
// directory or a missing file is not an error.
func (DirectoryDeploymentStore) Read(_ context.Context, base string, path string) (entities.AdapterFile, bool, error) {
	root, err := os.OpenRoot(base)
	if stderrors.Is(err, fs.ErrNotExist) {
		return entities.AdapterFile{}, false, nil
	}
	if err != nil {
		return entities.AdapterFile{}, false, domainerrors.Wrap(domainerrors.InstallFailed, err, base)
	}
	defer root.Close()
	target := filepath.FromSlash(path)
	information, err := root.Stat(target)
	if stderrors.Is(err, fs.ErrNotExist) || stderrors.Is(err, errNotDirectory) {
		return entities.AdapterFile{}, false, nil
	}
	if err != nil {
		return entities.AdapterFile{}, false, domainerrors.Wrap(domainerrors.InstallFailed, err, path)
	}
	if information.IsDir() {
		return entities.AdapterFile{}, false, domainerrors.New(domainerrors.InstallFailed, path+" is a directory where the package needs a file")
	}
	content, err := root.ReadFile(target)
	if err != nil {
		return entities.AdapterFile{}, false, domainerrors.Wrap(domainerrors.InstallFailed, err, path)
	}
	return entities.AdapterFile{Path: path, Content: content, Executable: information.Mode()&executableBits != 0}, true, nil
}

// Write replaces a file, creates missing directories and sets the mode of the file.
func (DirectoryDeploymentStore) Write(_ context.Context, base string, file entities.AdapterFile) error {
	if err := os.MkdirAll(base, deploymentDirectoryMode); err != nil {
		return domainerrors.Wrap(domainerrors.InstallFailed, err, base)
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return domainerrors.Wrap(domainerrors.InstallFailed, err, base)
	}
	defer root.Close()
	target := filepath.FromSlash(file.Path)
	if err := root.MkdirAll(filepath.Dir(target), deploymentDirectoryMode); err != nil {
		return domainerrors.Wrap(domainerrors.InstallFailed, err, file.Path)
	}
	if err := root.WriteFile(target, file.Content, deploymentModes[file.Executable]); err != nil {
		return domainerrors.Wrap(domainerrors.InstallFailed, err, file.Path)
	}
	if err := root.Chmod(target, deploymentModes[file.Executable]); err != nil {
		return domainerrors.Wrap(domainerrors.InstallFailed, err, file.Path)
	}
	return nil
}

// Remove deletes a file and then every directory it leaves empty, up to the base
// directory. A file that is already gone is not an error.
func (DirectoryDeploymentStore) Remove(_ context.Context, base string, path string) error {
	root, err := os.OpenRoot(base)
	if stderrors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return domainerrors.Wrap(domainerrors.InstallFailed, err, base)
	}
	defer root.Close()
	target := filepath.FromSlash(path)
	if err := root.Remove(target); err != nil && !stderrors.Is(err, fs.ErrNotExist) {
		return domainerrors.Wrap(domainerrors.InstallFailed, err, path)
	}
	for directory := filepath.Dir(target); directory != currentDirectory; directory = filepath.Dir(directory) {
		if root.Remove(directory) != nil {
			return nil
		}
	}
	return nil
}

// errNotDirectory is what the system reports when a parent of the path is a file.
var errNotDirectory error = syscall.ENOTDIR
