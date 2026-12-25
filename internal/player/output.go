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
	// path is the file it belongs to, "" for any, and pos where it was.
	path string
	pos  float64
	// ended is set at the end of the file. mpv says so too while a file
	// without sound has its video held.
	ended bool
}

// HoldVideo turns video off, for its render context to be freed: mpv
// gives up on a video track that's playing then, and on a file with
// nothing else. RestoreVideo turns it on again. Playback waits (see
// Wait) from here until the picture is back, or Continue.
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
	} else {
		p.Wait()
		h.pos, _ = p.h.Double("time-pos")
		h.ended, _ = p.h.Flag("eof-reached")
	}
	h.track, _ = p.h.String("vid")
	if h.track == "" {
		h.track = auto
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
		if p.wait.on && p.State.Seekable && !h.ended {
			// For audio and video to start together: alone, video starts
			// late and drops frames until it has caught up.
			p.wait.ready = false
			p.Seek(max(0, h.pos), true) // sound can begin a little before 0
		}
	}
	// Known now, rather than when the queued changes are processed.
	p.State.Tracks = nil
	p.readList("track-list", &p.State.Tracks)
	p.State.EOF, _ = p.h.Flag("eof-reached")
}

// Held reports whether HoldVideo turned video off.
func (p *Player) Held() bool { return p.held.option != "" }

// waiting is playback paused by Wait. State and the pause functions deal
// in what the user asked for meanwhile.
type waiting struct {
	on, paused bool
	// ready is set once the first picture and sound are decoded.
	ready bool
}

// Wait keeps playback from running until Continue, without it showing as
// paused.
func (p *Player) Wait() {
	if p.wait.on {
		return
	}
	paused, _ := p.h.Flag("pause")
	p.wait.on, p.wait.paused = true, paused
	p.State.Paused = paused
	p.setFlag("pause", true)
}

// Waiting reports whether playback is kept by Wait, and whether it could
// start: the picture is decoded, and State.Gamma known if there is one.
func (p *Player) Waiting() (on, ready bool) { return p.wait.on, p.wait.ready }

// Continue undoes Wait.
func (p *Player) Continue() {
	if !p.wait.on {
		return
	}
	p.wait.on = false
	p.setFlag("pause", p.wait.paused)
}

// largeVideo is the height from which mpv's better chroma scaler isn't
// worth its memory.
const largeVideo = 1440

// limitTextures has mpv scale a large video's colors with the graphics
// card's own filter. The default one draws them to textures of the
// video's size first, over 100 MB at 4K, for a difference that can't be
// seen in pixels that small. A cscale in mpv.conf stands.
func (p *Player) limitTextures() {
	t, ok := p.State.SelectedTrack(Video)
	if !ok || t.Height < largeVideo {
		return
	}
	set, _ := p.h.String("options/cscale")
	if def, _ := p.h.String("option-info/cscale/default-value"); set == def {
		p.setString("file-local-options/cscale", "bilinear")
	}
}
