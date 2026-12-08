package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

var configTemplates = map[string]string{
	"mpv.conf": `# mpv options, one per line: name=value
# The full list: https://mpv.io/manual/stable/#options
# Read when goplay starts; these override goplay's own settings.
#
# Examples:
# sub-font="Segoe UI"
# screenshot-format=png
# deband-iterations=2
`,
	"input.conf": `# Key bindings for mpv commands, one per line: KEY command
# The syntax: https://mpv.io/manual/stable/#input-conf
# goplay's own shortcuts come first (change them in Settings > Shortcuts);
# keys goplay doesn't use reach these bindings.
#
# Examples:
# ctrl+h cycle-values hwdec "auto-safe" "no"
# g cycle-values video-aspect-override "16:9" "4:3" "no"
`,
}

// openConfigFolder opens goplay's configuration folder, where settings,
// mpv.conf, input.conf and scripts live.
func (a *App) openConfigFolder() {
	if a.configDir == "" {
		return
	}
	if err := os.MkdirAll(filepath.Join(a.configDir, "scripts"), configDirPerm); err != nil {
		a.toastError(tr("Couldn't create the configuration folder: {error}", "error", err))
		return
	}
	a.openPath(a.configDir)
}

// editConfigFile opens mpv.conf or input.conf in a text editor, creating
// it with a short guide first.
func (a *App) editConfigFile(name string) {
	if a.configDir == "" {
		return
	}
	path := filepath.Join(a.configDir, name)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		if err := writeConfigTemplate(a.configDir, path, configTemplates[name]); err != nil {
			a.toastError(tr("Couldn't create {file}: {error}", "file", name, "error", err))
			return
		}
	}
	a.startDetached(textEditorCommand(path))
	a.toast(tr("{file} is read when GoPlay starts", "file", name))
}

// Permissions for the configuration folder and the files goplay creates
// in it: they're the user's own, and may hold paths and server addresses.
const (
	configDirPerm  = 0o750
	configFilePerm = 0o600
)

// writeConfigTemplate creates the configuration file at path in dir.
func writeConfigTemplate(dir, path, template string) error {
	if err := os.MkdirAll(dir, configDirPerm); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(template), configFilePerm)
}
