package app

import (
	"strings"

	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/mehran9675/goplay/internal/library"
)

// urlDialog asks for a link to play.
type urlDialog struct {
	modal
	u     *ui
	input *input.Input
}

func (d *urlDialog) show() {
	d.input.SetText("")
	d.open = true
	d.input.Focus()
	// A link on the clipboard fills the field.
	d.u.a.g.ReadClipboard(func(text string) {
		text = strings.TrimSpace(text)
		if d.open && d.input.Text() == "" && library.IsURL(text) {
			d.input.SetText(text)
			d.input.SelectAll()
		}
	})
}
