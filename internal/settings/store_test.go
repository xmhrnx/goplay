package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNullSettingsAreWritable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("null"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	s.Set(KeySeekStep, "10")
	s.SetKeys("open", []string{"F2"})
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
}

func TestFlushRetriesFailedWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	s.Set(KeySeekStep, "10")
	// Make the rename fail even when the test runs as root.
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := s.Flush(); err == nil {
		t.Fatal("Flush succeeded with a directory in place of the file")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	saved, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := saved.Get(KeySeekStep); got != "10" {
		t.Errorf("seek step after retry = %q, want 10", got)
	}
}

func TestExplicitEmptySetting(t *testing.T) {
	s, _ := Load("")
	s.Set(KeyAudioDevice, "")
	if got := s.Get(KeyAudioDevice); got != "" {
		t.Errorf("explicit empty setting = %q, want empty", got)
	}
}
