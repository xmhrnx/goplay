package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLifecycle(t *testing.T) {
	home := filepath.Join(t.TempDir(), "space % home")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	dir, err := installPath()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "data", "applications", desktop)
	run := func(app string) error {
		files := map[string]string{player: app, remover: "remove", desktop: "[Desktop Entry]\nExec=goplay %U\nIcon=com.mehran9675.goplay\n"}
		return install(dir, testArchive(t, files), func(float32) {})
	}
	const first = "#!/bin/sh\necho 1\n"
	const second = "#!/bin/sh\necho 2\n"
	// What an uninstall cut short leaves is no obstacle.
	if err := errors.Join(os.MkdirAll(dir, 0700), os.WriteFile(filepath.Join(dir, remover), nil, 0700)); err != nil {
		t.Fatal(err)
	}
	for _, app := range []string{first, second} {
		if err := run(app); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(b), "space %% home/.local/opt/goplay/goplay\" %U") {
		t.Fatalf("desktop launcher %q: %v", b, err)
	}
	if err := run("#!/bin/sh\nexit 1\n"); err == nil {
		t.Fatal("broken upgrade succeeded")
	}
	if b, err := os.ReadFile(filepath.Join(dir, player)); err != nil || string(b) != second {
		t.Fatal("previous installation not restored", err)
	}
	if err := uninstall(dir); err != nil {
		t.Fatal(err)
	}
	for _, item := range []string{dir, path} {
		if _, err := os.Stat(item); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s was not removed", item)
		}
	}
}
