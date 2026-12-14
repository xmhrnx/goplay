package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

// Store holds the current values. Changes are saved by Flush, which the
// app calls periodically and on exit, so dragging a slider doesn't
// rewrite the file every frame. It is safe for concurrent use.
type Store struct {
	mu     sync.Mutex
	path   string
	values map[string]string
	dirty  bool
}

// utf8BOM is the byte-order mark some editors (Windows Notepad) write
// at the start of UTF-8 files.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// ConfigDir is goplay's folder in the user's config directory, which
// holds settings.json, mpv.conf and mpv's watch-later (resume) data.
func ConfigDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "goplay"), nil
}

// Load reads the settings saved at path. A missing file yields the
// defaults; values for unknown keys are kept, so settings saved by a
// newer goplay survive.
func Load(path string) (*Store, error) {
	s := &Store{path: path, values: map[string]string{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	// Editors such as Windows Notepad may save with a byte-order mark.
	data = bytes.TrimPrefix(data, utf8BOM)
	var values map[string]string
	if err := json.Unmarshal(data, &values); err != nil {
		return s, err
	}
	// A JSON null decodes to a nil map. Keep the writable default.
	if values != nil {
		s.values = values
	}
	return s, nil
}

// Path is where the store saves.
func (s *Store) Path() string { return s.path }

// Get returns the value of key, or its default.
func (s *Store) Get(key string) string {
	s.mu.Lock()
	v, ok := s.values[key]
	s.mu.Unlock()
	if ok {
		return v
	}
	if d := Lookup(key); d != nil {
		return d.Default
	}
	return ""
}

// Bool reports whether a Toggle setting is on.
func (s *Store) Bool(key string) bool { return s.Get(key) == Yes }

// Float returns a numeric setting, or 0 if it doesn't parse.
func (s *Store) Float(key string) float64 {
	f, _ := strconv.ParseFloat(s.Get(key), 64)
	return f
}

// Set changes a value; Flush saves it. Setting a value back to its
// default removes it from the file, so later default changes apply.
func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := Lookup(key); d != nil && d.Default == value {
		if _, ok := s.values[key]; ok {
			delete(s.values, key)
			s.dirty = true
		}
		return
	}
	if old, ok := s.values[key]; !ok || old != value {
		s.values[key] = value
		s.dirty = true
	}
}

// Reset restores every setting in the dialog to its default; Flush
// saves it. Key bindings and remembered values (the volume) stay.
func (s *Store) Reset() {
	s.mu.Lock()
	for i := range Defs {
		delete(s.values, Defs[i].Key)
	}
	s.dirty = true
	s.mu.Unlock()
}

// Flush saves the values if they changed since the last save.
func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty || s.path == "" {
		return nil
	}
	data, err := json.MarshalIndent(s.values, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o750); err != nil {
		return err
	}
	// Write then rename, so a crash mid-write can't corrupt the file.
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	s.dirty = false
	return nil
}
