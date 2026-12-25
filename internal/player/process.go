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
			p.State.Path, _ = p.h.String("path")
			p.wait.ready = false
			p.State.Gamma = ""
			changed = true
			if p.OnStartFile != nil {
				p.OnStartFile()
			}
		case mpv.EventPlaybackRestart:
			// The picture's properties can still be queued behind this.
			p.State.Gamma, _ = p.h.String("video-params/gamma")
			p.wait.ready = true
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
			p.limitTextures()
			if p.OnFileLoaded != nil {
				p.OnFileLoaded()
			}
		case mpv.EventEndFile:
			changed = true
			if ev.EndReason != mpv.EndRedirect {
				p.State.Loading = false
			}
			p.Continue()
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
