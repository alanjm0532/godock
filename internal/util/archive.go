package util

import (
	"archive/tar"
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const maxArchiveEntrySize = 256 << 20

// ExtractArchive extracts a TAR or ZIP file into destination. Callers should
// provide a staging directory because an error may leave partial output.
// A .tar extension selects TAR, and other extensions are read as ZIP.
func ExtractArchive(source *ImportFile, destination *PluginFiles) error {
	if strings.EqualFold(filepath.Ext(source.file.Name()), ".tar") {
		return extractTar(source.file, destination.root)
	}
	return extractZip(source.file, destination.root)
}

func extractZip(source *os.File, destination *os.Root) error {
	info, err := source.Stat()
	if err != nil {
		return err
	}
	archive, err := zip.NewReader(source, info.Size())
	if err != nil {
		return fmt.Errorf("open zip archive: %w", err)
	}
	seen := make(map[string]struct{}, len(archive.File))
	for _, file := range archive.File {
		name, entryErr := archiveEntryName(file.Name)
		if entryErr != nil {
			return entryErr
		}
		input, entryErr := file.Open()
		if entryErr != nil {
			return entryErr
		}
		entryErr = writeArchiveEntry(destination, seen, name, file.Mode(), file.FileInfo().IsDir(), input)
		_ = input.Close()
		if entryErr != nil {
			return entryErr
		}
	}
	return nil
}

func extractTar(source io.Reader, destination *os.Root) error {
	reader := tar.NewReader(source)
	seen := make(map[string]struct{})
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read tar archive: %w", err)
		}
		name, err := archiveEntryName(header.Name)
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeDir {
			return fmt.Errorf("archive entry %q has unsupported type", name)
		}
		err = writeArchiveEntry(destination, seen, name, header.FileInfo().Mode(), header.FileInfo().IsDir(), reader)
		if err != nil {
			return err
		}
	}
}

func writeArchiveEntry(destination *os.Root, seen map[string]struct{}, name string, mode os.FileMode, directory bool, input io.Reader) error {
	if _, exists := seen[name]; exists {
		return fmt.Errorf("duplicate archive entry %q", name)
	}
	seen[name] = struct{}{}
	if directory {
		return destination.MkdirAll(name, 0o750)
	}
	if mode&os.ModeSymlink != 0 {
		return fmt.Errorf("archive entry %q is a symbolic link", name)
	}
	if err := destination.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	output, err := destination.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	written, copyErr := io.Copy(output, io.LimitReader(input, maxArchiveEntrySize+1))
	closeErr := output.Close()
	if copyErr == nil && written > maxArchiveEntrySize {
		copyErr = fmt.Errorf("archive entry %q exceeds the size limit", name)
	}
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func archiveEntryName(name string) (string, error) {
	clean := path.Clean(strings.ReplaceAll(name, "\\", "/"))
	local, err := filepath.Localize(clean)
	if err != nil || clean == "." {
		return "", fmt.Errorf("invalid archive path %q", name)
	}
	return local, nil
}
