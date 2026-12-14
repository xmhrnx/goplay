package app

import (
	"strings"

	"github.com/xmhrnx/giode/v2/ui/elements"
)

func rowsFor[T any](items []T, view func(T) elements.Element) []elements.Element {
	rows := make([]elements.Element, len(items))
	for i, item := range items {
		rows[i] = view(item)
	}
	return rows
}

func (n *netMedia) breadcrumb() string {
	crumbs := make([]string, len(n.path))
	for i, f := range n.path {
		crumbs[i] = f.title
	}
	return strings.Join(crumbs, "  ›  ")
}

func (w *welcomeScreen) finishedNote() string {
	st := &w.u.a.player.State
	if n := len(st.Playlist); n > 1 {
		return tr("All {count} files in the playlist have played.", "count", n)
	}
	return displayTitle(st)
}

func (w *welcomeScreen) recentRows(finished bool) []elements.Element {
	limit := 6
	if finished {
		limit = 3
	}
	return rowsFor(w.u.a.history.First(limit), w.recentRow)
}
