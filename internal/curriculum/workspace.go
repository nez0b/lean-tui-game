package curriculum

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Path is where the player's copy of a mission lives. It sits inside the pack
// so that an outside editor finds the right Lean version.
func (m *Mission) Path() string {
	return filepath.Join(m.Unit.Course.Pack.Dir, "workspace", m.Unit.Course.ID, m.Unit.ID, m.Name+".lean")
}

// Read returns the player's file, or the untouched template before the first
// edit.
func (m *Mission) Read() (string, error) {
	raw, err := os.ReadFile(m.Path())
	if errors.Is(err, fs.ErrNotExist) {
		return m.Template, nil
	}
	return string(raw), err
}

// Write saves the player's file.
func (m *Mission) Write(text string) error { return WriteFile(m.Path(), []byte(text)) }

// Reset puts the template back. The old attempt is kept beside it.
func (m *Mission) Reset(now time.Time) error {
	path := m.Path()
	err := os.Rename(path, path+"."+now.Format("2006-01-02-150405")+".old")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return m.Write(m.Template)
}

// WriteFile replaces a file in one step, so a crash or a full disk cannot
// leave half of it.
func WriteFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".voyage-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
