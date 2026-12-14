package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/button"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

// shortcutEditor is the settings dialog's Shortcuts page: every command
// with its shortcuts, changed by clicking one and pressing new keys.
type shortcutEditor struct {
	u        *ui
	scroll   *scroll.Scroll
	resetAll *button.Button

	// capture is the action whose shortcut is being recorded, and which
	// of its shortcuts (-1 adds one).
	capture    string
	captureIdx int
}

func (e *shortcutEditor) shortcutRows() []elements.Element {
	a := e.u.a
	if e.capture != "" {
		// Above the dialog's own, so Escape cancels the recording.
		elements.HandleDismiss(func() { e.capture = "" })
	}
	var rows []elements.Element
	for _, cat := range a.actions.Categories() {
		rows = append(rows, shortcutHeading(cat))
		for _, act := range a.actions.All() {
			if act.Category != cat || act.Hidden {
				continue
			}
			rows = append(rows, e.row(act))
		}
	}
	return rows
}

func (a *App) resetShortcuts() {
	a.settings.ResetKeys()
	for _, act := range a.actions.All() {
		a.actions.SetCustom(act.ID, nil)
	}
	a.toast(tr("Shortcuts reset"))
}
