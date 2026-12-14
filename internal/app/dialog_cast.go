package app

import (
	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/ui/components/button"
)

// castDialog lists the TVs and speakers to cast to.
type castDialog struct {
	modal
	u                      *ui
	rescan, stop, closeBtn *button.Button
}

func (d *castDialog) show() {
	d.open = true
	if !d.u.a.casting() {
		d.u.a.startCastScan()
	}
}

func (d *castDialog) layout(gtx layout.Context) {
	d.dlg.Layout(gtx)
	if !d.open && d.u.a.cast.scanning {
		d.u.a.stopCastScan()
	}
}
