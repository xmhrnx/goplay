package player

import "strconv"

// readPlaylist keeps media server names only while their URLs are queued.
// Rebuilding the map also releases its storage after a large folder closes.
func (p *Player) readPlaylist() {
	var entries []PlaylistEntry
	if !p.readList("playlist", &entries) {
		return
	}
	p.State.Playlist = entries
	if len(p.titles) == 0 {
		return
	}
	active := make(map[string]string)
	for i, e := range entries {
		if title := p.titles[e.Filename]; title != "" {
			active[e.Filename] = title
			if e.Title == "" {
				entries[i].Title = title
			}
		}
	}
	p.titles = active
}

// PlaylistNext plays the next playlist entry.
func (p *Player) PlaylistNext() { p.command("playlist-next") }

// PlaylistPrev plays the previous playlist entry.
func (p *Player) PlaylistPrev() { p.command("playlist-prev") }

// PlaylistPlay plays entry i.
func (p *Player) PlaylistPlay(i int) { p.command("playlist-play-index", strconv.Itoa(i)) }

// PlaylistRemove removes entry i.
func (p *Player) PlaylistRemove(i int) { p.command("playlist-remove", strconv.Itoa(i)) }

// PlaylistMove moves entry from to before entry to.
func (p *Player) PlaylistMove(from, to int) {
	p.command("playlist-move", strconv.Itoa(from), strconv.Itoa(to))
}

// PlaylistShuffle shuffles the playlist.
func (p *Player) PlaylistShuffle() { p.command("playlist-shuffle") }

// PlaylistClear removes every entry but the playing one.
func (p *Player) PlaylistClear() { p.command("playlist-clear") }
