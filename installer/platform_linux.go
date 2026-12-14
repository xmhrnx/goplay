package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	player       = "goplay"
	remover      = "uninstall"
	desktop      = "com.mehran9675.goplay.desktop"
	platformNote = "Install for your account and add GoPlay to your apps. Playback requires your system’s libmpv."
)

func dataHome() (string, error) {
	if xdg := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(xdg) {
		return xdg, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share"), nil
}

func installPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "opt", "goplay"), nil
}

func launcher(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, desktop))
	if err != nil {
		return "", err
	}
	if strings.ContainsAny(dir, "\n\r") {
		return "", errors.New("unsupported line break in home directory")
	}
	// Desktop Entry values are unescaped once before Exec is parsed.
	path := strings.NewReplacer("\\", "\\\\\\\\", "\"", "\\\\\"", "$", "\\\\$", "`", "\\\\`", "%", "%%").Replace(filepath.Join(dir, player))
	s := strings.Replace(string(data), "[Desktop Entry]", "[Desktop Entry]\nX-GoPlay-Setup=true", 1)
	s = strings.Replace(s, "Exec=goplay %U", "Exec=\""+path+"\" %U", 1)
	icon := filepath.Join(dir, "com.mehran9675.goplay.png")
	return strings.Replace(s, "Icon=com.mehran9675.goplay", "Icon="+strings.ReplaceAll(icon, "\\", "\\\\"), 1), nil
}

// ELF programs can keep using the previous inode after replacement.
func checkClosed(string) error { return nil }

func register(dir string) error {
	// Resolve the player’s system dependencies before committing the update.
	if out, err := exec.Command(filepath.Join(dir, player), "--version").CombinedOutput(); err != nil {
		return fmt.Errorf("GoPlay could not start. Check that libmpv is installed. %s (%w)", strings.TrimSpace(string(out)), err)
	}

	home, err := dataHome()
	if err != nil {
		return err
	}
	apps := filepath.Join(home, "applications")
	if err := os.MkdirAll(apps, 0755); err != nil {
		return err
	}
	content, err := launcher(dir)
	if err != nil {
		return err
	}
	target := filepath.Join(apps, desktop)
	if previous, err := os.ReadFile(target); err == nil {
		if !strings.Contains(string(previous), "\nX-GoPlay-Setup=true\n") {
			return fmt.Errorf("a different launcher already exists at %s", target)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	f, err := os.CreateTemp(apps, ".goplay-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(content)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), target)
}

func unregister(dir string) error {
	home, err := dataHome()
	if err != nil {
		return err
	}
	path := filepath.Join(home, "applications", desktop)
	content, err := launcher(dir)
	if err != nil {
		return err
	}
	old, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if string(old) == content {
		return os.Remove(path)
	}
	return nil
}

func removeInstalledFiles(dir string) error { return os.RemoveAll(dir) }
