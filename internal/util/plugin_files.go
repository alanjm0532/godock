package util

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/alanjm0532/godock/internal/app/entity"
	"github.com/egoist/mygo"
	"github.com/google/uuid"
)

// PluginFiles provides access to paths relative to a entity data directory.
type PluginFiles struct {
	root *os.Root
}

// OpenPluginData opens the data directory named after the entity's ID.
func OpenPluginData(p entity.Plugin) (*PluginFiles, error) {
	id := p.Manifest().ID
	if !validDataDirectoryName(id) {
		return nil, fmt.Errorf("invalid entity ID for a data directory: %q", id)
	}

	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(dataDir, 0o750); err != nil {
		return nil, err
	}
	appData, err := os.OpenRoot(dataDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = appData.Close() }()
	plugins, err := makeDataSubdir(appData, "plugins")
	if err != nil {
		return nil, err
	}
	defer func() { _ = plugins.Close() }()
	root, err := makeDataSubdir(plugins, id)
	if err != nil {
		return nil, err
	}
	return &PluginFiles{root: root}, nil
}

func makeDataSubdir(parent *os.Root, name string) (*os.Root, error) {
	if err := parent.Mkdir(name, 0o750); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	return openDataSubdir(parent, name)
}

func validDataDirectoryName(name string) bool {
	return filepath.IsLocal(name) && name != "." && filepath.Base(name) == name
}

func openDataSubdir(parent *os.Root, name string) (*os.Root, error) {
	if !validDataDirectoryName(name) {
		return nil, fmt.Errorf("invalid data directory name %q", name)
	}
	info, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("data directory %q must be a directory", name)
	}
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	// Reject a different directory if the entry was replaced after Lstat.
	opened, err := child.Stat(".")
	if err == nil && os.SameFile(info, opened) {
		return child, nil
	}
	_ = child.Close()
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("data directory %q changed while opening", name)
}

// OpenSubdir opens a direct child as a separate filesystem root.
func (files *PluginFiles) OpenSubdir(name string) (*PluginFiles, error) {
	root, err := openDataSubdir(files.root, name)
	if err != nil {
		return nil, err
	}
	return &PluginFiles{root: root}, nil
}

func (files *PluginFiles) Close() error {
	return files.root.Close()
}

func (files *PluginFiles) ReadFile(name string) ([]byte, error) {
	return files.root.ReadFile(name)
}

func (files *PluginFiles) WriteFile(name string, data []byte) error {
	return files.root.WriteFile(name, data, 0o600)
}

// CheckFile checks that name identifies a regular file within the directory.
func (files *PluginFiles) CheckFile(name string) error {
	info, err := files.root.Stat(name)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%q is not a regular file", name)
	}
	return nil
}

func (files *PluginFiles) Remove(name string) error {
	return files.root.Remove(name)
}

// RemoveSubdir removes a direct child directory and its contents.
func (files *PluginFiles) RemoveSubdir(name string) error {
	if !validDataDirectoryName(name) {
		return fmt.Errorf("invalid data directory name %q", name)
	}
	return files.root.RemoveAll(name)
}

// InstallDir prepares data in a temporary child directory. prepare returns
// "." to install its root or the name of a direct child to install.
func (files *PluginFiles) InstallDir(name string, prepare func(*PluginFiles) (string, error)) error {
	if !validDataDirectoryName(name) {
		return fmt.Errorf("invalid data directory name %q", name)
	}
	temporary := "." + uuid.NewString() + ".tmp"
	if err := files.root.Mkdir(temporary, 0o750); err != nil {
		return err
	}
	defer func() { _ = files.RemoveSubdir(temporary) }()

	staging, openErr := files.OpenSubdir(temporary)
	if openErr != nil {
		return openErr
	}
	content, err := func() (string, error) {
		defer func() { _ = staging.Close() }()
		content, err := prepare(staging)
		if err != nil || content == "." {
			return content, err
		}
		child, err := staging.OpenSubdir(content)
		if err != nil {
			return "", err
		}
		return content, child.Close()
	}()
	if err != nil {
		return err
	}
	return files.root.Rename(filepath.Join(temporary, content), name)
}

// ImportFile is a read-only file selected by the user.
type ImportFile struct {
	file *os.File
}

func (source *ImportFile) Close() error {
	return source.file.Close()
}

// Stem returns the selected file's base name without its extension.
func (source *ImportFile) Stem() string {
	name := filepath.Base(source.file.Name())
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// PickImportFile opens the file the user selects in a native dialog for reading.
// The caller closes the file. A nil file with no error means the user canceled.
func PickImportFile(options mygo.OpenDialogOptions) (*ImportFile, error) {
	paths, err := mygo.Dialog.Open(options)
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	file, err := os.Open(paths[0]) // #nosec G304 -- the path comes from the native file picker.
	if err != nil {
		return nil, err
	}
	return &ImportFile{file: file}, nil
}

// SaveExportFile writes to a destination chosen by the user. If the picker
// returns a name without an extension, adding one must not replace a file the
// picker did not ask the user to overwrite.
func SaveExportFile(options mygo.SaveDialogOptions, defaultExtension string, data []byte) (bool, error) {
	name, err := mygo.Dialog.Save(options)
	if err != nil || name == "" {
		return false, err
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if filepath.Ext(name) == "" && defaultExtension != "" {
		name += defaultExtension
		flags = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}
	file, err := os.OpenFile(name, flags, 0o600) // #nosec G304 -- the path comes from the native save dialog.
	if err != nil {
		return false, err
	}
	_, writeErr := file.Write(data)
	err = errors.Join(writeErr, file.Close())
	return err == nil, err
}
