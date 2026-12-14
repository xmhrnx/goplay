//go:build !darwin

package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func testArchive(t *testing.T, files map[string]string) payload {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for path, contents := range files {
		f, err := w.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(contents)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return payload{bytes.NewReader(buf.Bytes()), int64(buf.Len())}
}

func TestRejectInvalidPayload(t *testing.T) {
	for _, path := range []string{"../escape", "sub/file", "..\\escape", "/absolute", manifest} {
		t.Run(path, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "stage")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			data := testArchive(t, map[string]string{player: "player", remover: "remove", path: "wrong"})
			if err := extract(dir, data, func(float32) {}); err == nil {
				t.Fatal("accepted invalid path")
			}
		})
	}
}

func TestProtectOtherFiles(t *testing.T) {
	dir := t.TempDir()
	data := testArchive(t, map[string]string{player: "player", remover: "remove"})
	if err := extract(dir, data, func(float32) {}); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(other, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := install(dir, data, func(float32) {}); err == nil {
		t.Fatal("replaced an unknown file")
	}
	if err := uninstall(dir); err == nil {
		t.Fatal("removed an unknown file")
	}
	if b, err := os.ReadFile(other); err != nil || string(b) != "keep" {
		t.Fatal("unexpected file change", err)
	}
}
