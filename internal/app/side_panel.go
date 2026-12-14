package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
	"github.com/xmhrnx/giode/v2/ui/components/virtuallist"
)

const (
	panelPlaylist = iota
	panelChapters
)

// sidePanel slides in from the right with the playlist and chapters.
type sidePanel struct {
	u        *ui
	tabs     *segmented.Control
	playlist *virtuallist.List
	chapters *virtuallist.List
	close    *iconbutton.Button
	add      *iconbutton.Button
	shuffle  *iconbutton.Button
	clear    *iconbutton.Button
}

func (p *sidePanel) opened() {
	p.tabs.SetSelected(p.u.panelTab)
	p.scrollToCurrent()
}

func (p *sidePanel) scrollToCurrent() {
	st := &p.u.a.player.State
	if st.PlaylistPos >= 0 {
		p.playlist.ScrollToIndex(st.PlaylistPos, virtuallist.AlignNearest)
	}
	if st.Chapter >= 0 {
		p.chapters.ScrollToIndex(st.Chapter, virtuallist.AlignNearest)
	}
}
