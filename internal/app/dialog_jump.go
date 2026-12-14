package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/mehran9675/goplay/internal/player"
)

// jumpDialog asks for a time to go to.
type jumpDialog struct {
	modal
	u     *ui
	input *input.Input
}

func (d *jumpDialog) show() {
	d.input.SetText(player.FormatTime(d.u.a.player.State.Position))
	d.open = true
	d.input.Focus()
	d.input.SelectAll()
}

// jumpTo seeks to a time typed as h:mm:ss, m:ss, seconds or a percentage.
func (d *jumpDialog) jumpTo(s string) {
	a := d.u.a
	t, ok := parseTimeInput(s, a.player.State.Duration)
	if !ok {
		a.toastError(tr("That isn't a time: try 1:23:45, 83 or 50%"))
		return
	}
	d.open = false
	a.seekTo(t)
}
