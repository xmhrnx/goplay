package app

import (
	"strings"

	"github.com/mehran9675/goplay/internal/cast"
	"github.com/mehran9675/goplay/internal/player"
)

func entryDetails(e cast.MediaEntry) (string, string) {
	icon, sub := iconFile, ""
	switch {
	case e.Folder:
		icon = "folder"
		if e.Count >= 0 {
			sub = tr("{count} items", "count", e.Count)
		}
	case e.Audio && !e.Video:
		icon = "audio"
		sub = strings.Join(nonEmpty(e.Artist, e.Album), " · ")
	}
	if !e.Folder && e.Duration > 0 {
		sub = strings.Join(nonEmpty(sub, player.FormatTime(e.Duration)), " · ")
	}
	return icon, sub
}

func (n *netMedia) indexOf(id string) int {
	for i := range n.entries {
		if n.entries[i].ID == id {
			return i
		}
	}
	return -1
}

func nonEmpty(ss ...string) []string {
	var out []string
	for _, s := range ss {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// The list may have changed since the row was built.
func (n *netMedia) activateID(id string) {
	if idx := n.indexOf(id); idx >= 0 {
		n.activate(idx)
	}
}
