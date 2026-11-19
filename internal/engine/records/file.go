package records

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// FormatVersion is the version of the files this package reads and writes.
// A file with another version is treated as unreadable.
const FormatVersion = 1

// Storage keeps the bytes of one records file: a file on disk in the
// terminal, the browser's storage on the web.
type Storage interface {
	// Read returns the stored bytes, or nil when nothing is stored yet.
	Read() ([]byte, error)
	// Write replaces the stored bytes. A failed write leaves the old ones.
	Write(data []byte) error
	// SetAside moves unreadable bytes out of the way, keeping them for a
	// person to look at, so the next Read finds nothing.
	SetAside() error
}

// DefaultDir is where the collection keeps its files: the user's config
// directory, under retro-games.
func DefaultDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "retro-games"), nil
}

// File is the Storage of a file at a path. An unreadable file is set aside
// as path.bad.
type File string

// Read returns the file's bytes; a missing file is nothing stored.
func (f File) Read() ([]byte, error) {
	data, err := os.ReadFile(string(f))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if data == nil && err == nil {
		data = []byte{} // an empty file is stored, and unreadable
	}
	return data, err
}

// Write writes data through a temporary file renamed into place, so a
// failed write leaves the old file whole.
func (f File) Write(data []byte) error {
	path := string(f)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// SetAside renames the file to path.bad.
func (f File) SetAside() error {
	path := string(f)
	if err := os.Rename(path, path+".bad"); err != nil {
		return fmt.Errorf("keep unreadable %s aside: %w", path, err)
	}
	return nil
}

// load decodes s into a new T. Nothing stored gives the zero T. Bytes that
// do not decode, or have another FormatVersion, are set aside so corrupt
// records never block playing, and give the zero T.
func load[T any](s Storage, version func(T) int) (T, error) {
	var zero, v T
	data, err := s.Read()
	if err != nil {
		return zero, err
	}
	if data == nil {
		return zero, nil
	}
	if json.Unmarshal(data, &v) == nil && version(v) == FormatVersion {
		return v, nil
	}
	if err := s.SetAside(); err != nil {
		return zero, err
	}
	return zero, nil
}

// store writes v to s as indented JSON. A nil s keeps everything in memory.
func store(s Storage, v any) error {
	if s == nil {
		return nil
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return s.Write(append(data, '\n'))
}
