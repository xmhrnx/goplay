package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/virtuallist"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"github.com/mehran9675/goplay/internal/actions"
)

// paletteDialog is the command palette: every command, found by typing.
type paletteDialog struct {
	modal
	u       *ui
	input   *input.Input
	list    *virtuallist.List
	matches []*actions.Action
}

func (d *paletteDialog) show() {
	d.input.SetText("")
	d.open = true
	d.input.Focus()
}

func (d *paletteDialog) run(i int) {
	if i < 0 || i >= len(d.matches) {
		return
	}
	act := d.matches[i]
	d.open = false
	if act.IsEnabled() {
		elements.AfterLayout(act.Run)
	}
}
