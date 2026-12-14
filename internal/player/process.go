package player

import "github.com/mehran9675/goplay/internal/mpv"

// Process handles all waiting mpv events, updating State and running
// the callbacks. It reports whether anything changed.
func (p *Player) Process() bool {
	changed := false
	for {
		ev := p.h.Wait(0)
		switch ev.ID {
		case mpv.EventNone:
			return changed
		case mpv.EventPropertyChange:
			// Observe IDs are the index in observed plus one.
			if ev.Reply >= 1 && ev.Reply <= uint64(len(observed)) {
				observed[ev.Reply-1].apply(p, &ev)
				changed = true
			}
		case mpv.EventStartFile:
			p.State.Loading = true
			p.audioTrack = 0
			changed = true
		case mpv.EventFileLoaded:
			p.State.Loading = false
			changed = true
			// The property updates for the new file can still be queued
			// behind this event: read what the callback needs now.
			p.State.Path, _ = p.h.String("path")
			mt, _ := p.h.String("media-title")
			p.State.Title = p.titleOf(p.State.Path, mt)
			p.State.Duration, _ = p.h.Double("duration")
			p.State.Tracks = nil
			p.readList("track-list", &p.State.Tracks)
			p.noteAudioTrack()
			if p.OnFileLoaded != nil {
				p.OnFileLoaded()
			}
		case mpv.EventEndFile:
			changed = true
			if ev.EndReason != mpv.EndRedirect {
				p.State.Loading = false
			}
			if p.OnEndFile != nil {
				p.OnEndFile(ev.EndReason, ev.Error)
			}
		case mpv.EventLogMessage:
			if p.OnLog != nil {
				p.OnLog(ev.LogLevel, ev.LogPrefix, ev.LogText)
			}
		case mpv.EventShutdown:
			return true
		default:
			// The rest (seeks, reconfigs, command replies) show up in
			// the observed properties.
		}
	}
}
