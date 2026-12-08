package app

import (
	"fmt"
	"os"
)

// saveHistory writes the recently played list. It's saved as a side
// effect of playing, so a failure goes to the log rather than
// interrupting the video.
func (a *App) saveHistory() {
	if err := a.history.Save(); err != nil {
		a.appendLog("error", "goplay", "saving the recently played list: "+err.Error())
	}
}

// clearHistory empties the recently played list at the user's request.
func (a *App) clearHistory() {
	a.history.Clear()
	if err := a.history.Save(); err != nil {
		a.toastError(tr("Couldn't save the recently played list: {error}", "error", err))
	}
}

// saveSettings writes changed settings, telling the user if it can't.
func (a *App) saveSettings() {
	if err := a.settings.Flush(); err != nil {
		a.toastError(tr("Couldn't save the settings: {error}", "error", err))
	}
}

// saveOnShutdown writes the recently played list and the settings once
// the window has gone, so failures can only be reported on stderr.
func (a *App) saveOnShutdown() {
	if err := a.history.Save(); err != nil {
		fmt.Fprintln(os.Stderr, "GoPlay: recent files:", err)
	}
	if err := a.settings.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, "GoPlay: settings:", err)
	}
}
