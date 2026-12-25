package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/xmhrnx/giode/v2"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	player       = "GoPlay.exe"
	remover      = "Uninstall.exe"
	platformNote = "Install for your account and add GoPlay to your Start menu and desktop."
	uninstallKey = "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\com.mehran9675.goplay"
	openKey      = "Software\\Classes\\Applications\\GoPlay.exe\\shell\\open\\command"
)

func installPath() (string, error) {
	home, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Programs", "GoPlay"), nil
}

func writeKey(path string, values map[string]string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	for name, value := range values {
		if err := k.SetStringValue(name, value); err != nil {
			return err
		}
	}
	return nil
}

// Use Windows' built-in shortcut writer. Pass paths as data, never as
// PowerShell source, including when a user name contains apostrophes.
func powershell(script string, env ...string) *exec.Cmd {
	program := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(program, "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), env...)
	return cmd
}

const links = `
$ErrorActionPreference = 'Stop'
$ws = New-Object -ComObject WScript.Shell
foreach ($name in 'Programs','Desktop') {
 $file = Join-Path $ws.SpecialFolders.Item($name) 'GoPlay.lnk'
 $link = $ws.CreateShortcut($file)
 if ($env:GOPLAY_MODE -eq 'add') {
  $link.TargetPath = $env:GOPLAY_EXE
  $link.Save()
 } elseif ($link.TargetPath -eq $env:GOPLAY_EXE) {
  Remove-Item -LiteralPath $file -ErrorAction SilentlyContinue
 }
}
`

func register(dir string) (err error) {
	exe := filepath.Join(dir, player)
	undo := "\"" + filepath.Join(dir, remover) + "\""
	defer func() {
		if err != nil {
			err = errors.Join(err, unregister(dir), giode.New(giode.Config{}).UninstallContextActions())
		}
	}()
	if err = writeKey(uninstallKey, map[string]string{
		"DisplayName": "GoPlay", "DisplayVersion": version, "Publisher": "Mehran Zahiroddini",
		"DisplayIcon": exe, "InstallLocation": dir, "UninstallString": undo, "QuietUninstallString": undo + " --uninstall",
	}); err != nil {
		return err
	}
	if err = writeKey(openKey, map[string]string{"": "\"" + exe + "\" \"%1\""}); err != nil {
		return err
	}
	if err = exec.Command(exe, "--register-actions").Run(); err != nil {
		return fmt.Errorf("adding Explorer actions: %w", err)
	}
	return powershell(links, "GOPLAY_MODE=add", "GOPLAY_EXE="+exe).Run()
}

func unregister(dir string) error {
	exe := filepath.Join(dir, player)
	var errs []error
	errs = append(errs, powershell(links, "GOPLAY_MODE=remove", "GOPLAY_EXE="+exe).Run())
	key := openKey
	for range 4 {
		if err := registry.DeleteKey(registry.CURRENT_USER, key); err != nil && !errors.Is(err, registry.ErrNotExist) {
			errs = append(errs, err)
			break
		}
		key = filepath.Dir(key)
	}
	if err := registry.DeleteKey(registry.CURRENT_USER, uninstallKey); err != nil && !errors.Is(err, registry.ErrNotExist) {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func removeInstalledFiles(dir string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if !strings.EqualFold(self, filepath.Join(dir, remover)) {
		return os.RemoveAll(dir)
	}
	// Windows locks the running .exe. Delete just that file after exit,
	// and remove the folder only if it is empty.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Name() == remover {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	cleanup := powershell(`Wait-Process -Id $env:GOPLAY_PID -ErrorAction SilentlyContinue
 Remove-Item -LiteralPath $env:GOPLAY_EXE
 [IO.Directory]::Delete([IO.Path]::GetDirectoryName($env:GOPLAY_EXE))`,
		"GOPLAY_EXE="+self, "GOPLAY_PID="+strconv.Itoa(os.Getpid()))
	cleanup.Dir = filepath.Dir(dir)
	return cleanup.Start()
}

// A running player holds its executable open. Check before changing
// shortcuts or removing any files, including the installation inventory.
func checkClosed(dir string) error {
	f, err := os.OpenFile(filepath.Join(dir, player), os.O_WRONLY, 0)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("close GoPlay and try again: %w", err)
	}
	return f.Close()
}
