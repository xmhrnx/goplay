package app

import (
	"path/filepath"
	"strings"

	"github.com/mehran9675/goplay/internal/library"
	"github.com/mehran9675/goplay/internal/player"
)

func recentDetails(r library.Recent) (string, string) {
	icon := iconFile
	where := filepath.Dir(r.Path)
	if library.IsURL(r.Path) {
		icon, where = "link", hostOf(r.Path)
	}
	meta := where
	if p := r.Progress(); p > 0.02 && p < 0.98 {
		meta = tr("{time} left · {where}", "time", player.FormatTime(r.Duration-r.Position), "where", where)
	}
	return icon, meta
}

// hostOf is a link's site, for the recent list.
func hostOf(u string) string {
	s := u
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimPrefix(s, "www.")
}
