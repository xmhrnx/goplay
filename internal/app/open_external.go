package app

import (
	"context"
	"os/exec"
	"runtime"
)

// Values of runtime.GOOS that goplay treats specially.
const (
	goosWindows = "windows"
	goosDarwin  = "darwin"
)

// openPath opens a file, folder or URL with the system's default
// application.
func (a *App) openPath(p string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case goosWindows:
		cmd = exec.CommandContext(context.Background(), "explorer", p)
	case goosDarwin:
		cmd = exec.CommandContext(context.Background(), "open", p)
	default:
		cmd = exec.CommandContext(context.Background(), "xdg-open", p)
	}
	a.startDetached(cmd)
}

func (a *App) openWebPage(u string) { a.openPath(u) }

// textEditorCommand opens path in the system's text editor.
func textEditorCommand(path string) *exec.Cmd {
	switch runtime.GOOS {
	case goosWindows:
		return exec.CommandContext(context.Background(), "notepad.exe", path)
	case goosDarwin:
		return exec.CommandContext(context.Background(), "open", "-t", path)
	default:
		return exec.CommandContext(context.Background(), "xdg-open", path)
	}
}

// startDetached starts an application the user asked for (a file
// manager, an editor) without waiting for it, telling the user if it
// can't start.
func (a *App) startDetached(cmd *exec.Cmd) {
	if err := cmd.Start(); err != nil {
		a.toastError(tr("Couldn't open {name}: {error}", "name", cmd.Path, "error", err))
		return
	}
	go func() {
		// The exit status is only worth a log line: openers report
		// failures their own way, and explorer exits with 1 even when it
		// opened the folder.
		if err := cmd.Wait(); err != nil {
			a.appendLog("warn", "goplay", cmd.Path+": "+err.Error())
		}
	}()
}
