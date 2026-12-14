package app

import (
	"context"
	"sync"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/ui/components/button"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/virtuallist"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"github.com/mehran9675/goplay/internal/cast"
)

// netMedia browses the media servers on the network (DLNA/UPnP: a NAS,
// Plex, Jellyfin, Windows' media sharing) and plays what they share.
type netMedia struct {
	modal
	u    *ui
	list *virtuallist.List

	scanMu     sync.Mutex
	scanCancel context.CancelFunc
	scanning   bool
	// scanGen tells a scan's results from those of one stopped before.
	scanGen int
	servers []*cast.MediaServer
	// silent are the saved addresses where no server answered.
	silent []string

	// server is the one being browsed, path the folders from its top
	// down to the one listed, entries that folder's contents.
	server  *cast.MediaServer
	path    []netFolder
	entries []cast.MediaEntry
	loading bool
	err     string
	// gen tells a listing that arrives late from one still wanted.
	gen int

	addrInput                               *input.Input
	back, rescan, playAll, closeBtn, addBtn *button.Button
}

type netFolder struct{ id, title string }

// show opens the window, looking for servers when none is being
// browsed.
func (n *netMedia) show() {
	n.open = true
	if n.server == nil {
		n.scan()
	}
}

func (n *netMedia) layout(gtx layout.Context) {
	n.dlg.Layout(gtx)
	if !n.open && n.scanning {
		n.stopScan()
	}
}

func (n *netMedia) content() elements.Element {
	if n.server == nil {
		return n.serversContent()
	}
	return n.folderContent()
}
