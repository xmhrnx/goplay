package player

import "strconv"

// Where the picture goes: the color space of the window's surface, and
// taking video away while the surface is made again.

// outputOptions are the mpv options SetHDROutput changes.
var outputOptions = []string{"target-trc", "target-prim", targetPeak, "icc-profile"}

const targetPeak = "target-peak"

// IsHDR reports whether the picture is HDR, and whether that's known: it
// isn't until the first frame is decoded.
func (s *State) IsHDR() (hdr, known bool) {
	return s.Gamma == "pq" || s.Gamma == "hlg", s.Gamma != ""
}

// SetHDROutput makes mpv draw PQ with BT.2020 colors, for a display that
// reaches peak cd/m².
func (p *Player) SetHDROutput(peak float64) {
	if p.sdrOutput == nil {
		p.sdrOutput = map[string]string{}
		for _, name := range outputOptions {
			p.sdrOutput[name], _ = p.h.String(name)
		}
		p.setString("target-trc", "pq")
		p.setString("target-prim", "bt.2020")
		if p.sdrOutput["icc-profile"] != "" {
			p.setString("icc-profile", "") // it's for the usual surface
		}
	}
	// A whole number, within mpv's limits.
	p.setString(targetPeak, strconv.Itoa(int(max(10, min(10000, peak)))))
}

// SetSDROutput undoes SetHDROutput.
func (p *Player) SetSDROutput() {
	for _, name := range outputOptions {
		if v, ok := p.sdrOutput[name]; ok {
			p.setString(name, v)
		}
	}
	p.sdrOutput = nil
}

// heldVideo is what HoldVideo turned off.
type heldVideo struct {
	// option is the one to give track back to; "" when nothing is held.
	option, track string
	// path is the file it belongs to, "" for any.
	path string
	// playing is set when playback was paused for it.
	playing bool
}

// HoldVideo turns video off, for its render context to be freed: mpv
// gives up on a video track that's playing then, and on a file with
// nothing else. RestoreVideo turns it on again.
func (p *Player) HoldVideo() {
	if p.Held() {
		return
	}
	h := &p.held
	// For this file alone, for mpv to choose the next one's track anew.
	h.option = "file-local-options/vid"
	h.path, _ = p.h.String("path")
	if h.path == "" {
		h.option = "vid" // nothing is open that a local option could belong to
	}
	h.track, _ = p.h.String("vid")
	if h.track == "" {
		h.track = auto
	}
	if _, ok := p.State.SelectedTrack(Audio); !ok && h.path != "" && !p.State.Paused {
		// Without a track mpv thinks it's at the end, and could stop there.
		h.playing = true
		p.setFlag("pause", true)
	}
	p.setString(h.option, "no")
}

// RestoreVideo undoes HoldVideo.
func (p *Player) RestoreVideo() {
	if !p.Held() {
		return
	}
	h := p.held
	p.held = heldVideo{}
	if path, _ := p.h.String("path"); h.path == "" || path == h.path {
		p.setString(h.option, h.track)
	}
	if h.playing {
		p.setFlag("pause", false)
	}
	// Known now, rather than when the queued changes are processed.
	p.State.Tracks = nil
	p.readList("track-list", &p.State.Tracks)
	p.State.EOF, _ = p.h.Flag("eof-reached")
}

// Held reports whether HoldVideo turned video off.
func (p *Player) Held() bool { return p.held.option != "" }
