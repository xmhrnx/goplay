package player

import (
	"path/filepath"
	"testing"
)

func TestNamesFollowPlaylist(t *testing.T) {
	p, dir := newTestPlayer(t)
	first := filepath.Join(dir, "chapters.mkv")
	second := filepath.Join(dir, "h264_1080p.mp4")
	p.Name(first, "One")
	p.Name(second, "Two")
	if err := p.Open([]string{first, second}, false); err != nil {
		t.Fatal(err)
	}
	p.waitFor(t, "both entries", func() bool { return len(p.State.Playlist) == 2 })
	p.PlaylistRemove(1)
	p.waitFor(t, "removed entry", func() bool { return len(p.State.Playlist) == 1 })
	if got := p.titleOf(first, "fallback"); got != "One" {
		t.Errorf("remaining entry = %q, want One", got)
	}
	if got := p.titleOf(second, "fallback"); got != "fallback" {
		t.Errorf("removed entry still named %q", got)
	}
	p.Stop()
	p.waitFor(t, "empty playlist", func() bool { return len(p.State.Playlist) == 0 })
	if len(p.titles) != 0 {
		t.Errorf("retained %d names after stopping", len(p.titles))
	}
}
