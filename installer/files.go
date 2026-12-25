//go:build !darwin

package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2"
)

const manifest = ".goplay-files"

// Check the complete inventory before replacing or deleting a directory.
// Media and preferences live outside this directory.
func managed(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not an installation folder", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			return fmt.Errorf("unexpected entry %q in %s", e.Name(), dir)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, manifest))
	if err != nil {
		return fmt.Errorf("cannot verify the GoPlay installation at %s: %w", dir, err)
	}
	names := strings.Split(string(data), "\n")
	if !slices.Contains(names, player) || !slices.Contains(names, remover) || len(names) != len(entries) {
		return fmt.Errorf("files have changed in %s. Move unexpected files out of the folder and try again", dir)
	}
	for i, e := range entries {
		if e.Name() != names[i] {
			return fmt.Errorf("unexpected file %q in %s", e.Name(), dir)
		}
	}
	return nil
}

// replaceable checks that setup can put a new version in dir's place: over
// its own installation, one by the setup used until 1.0.9, which kept no
// inventory, or what an uninstall left. Without an inventory only the kinds
// of files GoPlay installs may be there.
func replaceable(dir string) error {
	if _, err := os.Lstat(filepath.Join(dir, manifest)); !errors.Is(err, os.ErrNotExist) {
		return managed(dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := strings.ToLower(e.Name())
		known := name == strings.ToLower(player) || name == strings.ToLower(remover) || name == "installer-options.json" ||
			slices.Contains([]string{".exe", ".dll", ".ico"}, filepath.Ext(name))
		if !known || !e.Type().IsRegular() {
			return fmt.Errorf("%s holds %q, which isn't GoPlay's. Move it out of the folder and try again", dir, e.Name())
		}
	}
	return nil
}

func extract(dir string, data payload, report func(float32)) error {
	archive, err := zip.NewReader(data, data.size)
	if err != nil {
		return err
	}
	names := []string{manifest}
	var total, copied uint64
	for _, f := range archive.File {
		total += f.UncompressedSize64
	}
	if total == 0 {
		return errors.New("installer payload is empty")
	}
	for _, f := range archive.File {
		if !filepath.IsLocal(f.Name) || strings.ContainsAny(f.Name, "/\\:\n\r") || f.Name == manifest || !f.Mode().IsRegular() {
			return fmt.Errorf("unexpected installer entry %q", f.Name)
		}
		if err := writeEntry(dir, f); err != nil {
			return err
		}
		names = append(names, f.Name)
		copied += f.UncompressedSize64
		report(float32(copied) / float32(total) * .9)
	}
	slices.Sort(names)
	if err := os.WriteFile(filepath.Join(dir, manifest), []byte(strings.Join(names, "\n")), 0600); err != nil {
		return err
	}
	return managed(dir)
}

func writeEntry(dir string, f *zip.File) error {
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	mode := os.FileMode(0600)
	if f.Name == player || f.Name == remover {
		mode = 0700
	}
	out, err := os.OpenFile(filepath.Join(dir, f.Name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, src)
	return errors.Join(err, out.Close())
}

func launchPlayer(dir string) *exec.Cmd { return exec.Command(filepath.Join(dir, player)) }

func discardOld(dir string) error { return os.RemoveAll(dir) }

// Setup uses the player ID to remove file-manager actions even when
// libmpv is unavailable and the player cannot start.
func removeFiles(dir string) error {
	if err := giode.New(giode.Config{}).UninstallContextActions(); err != nil {
		return err
	}
	return removeInstalledFiles(dir)
}
