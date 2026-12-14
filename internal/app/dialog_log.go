package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/virtuallist"
)

// logDialog shows mpv's recent log lines.
type logDialog struct {
	modal
	list  *virtuallist.List
	lines []string
}

func (d *logDialog) show() { d.open = true }
