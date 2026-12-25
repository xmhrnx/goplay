package app

import (
	"fmt"
	"image"
	"math"

	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/goplay/internal/hdr"
	"github.com/mehran9675/goplay/internal/player"
	"github.com/mehran9675/goplay/internal/settings"
)

// HDR output: while HDR video plays on a display that shows HDR, the
// window gets an HDR surface (giode.App.SetHDR), which takes twice the
// memory of the usual one.
//
// Changing the surface makes the GL context again, and mpv's render
// context with it. mpv drops the video track if that happens while it
// plays, so video is turned off before and on again after:
//
//	updateHDR      wants the other surface: hold the video, ask for it
//	drawVideo      sees the surface it got, on the render thread
//	surfaceDrawn   sets mpv's output for it, and restores the video

// surface is what drawVideo learns about the window's surface.
type surface struct {
	hdr   bool
	space giode.GPUColorSpace
	// white and peak are the display's, in cd/m², 0 when unknown.
	white, peak float32
}

// hdrOutput is the UI goroutine's side.
type hdrOutput struct {
	// asked is the surface last asked for.
	asked bool
	// surface is the one last drawn to.
	surface surface
	// failed is set when the driver can't convert the picture: HDR isn't
	// tried again.
	failed bool
}

// switchFrames is how many frames a surface asked for gets to appear in,
// before the window is taken to keep the one it has: the frame being
// drawn meanwhile, and one in which the system's answer is awaited.
const switchFrames = 4

// bt2408White is SDR white in cd/m² in HDR video.
const bt2408White = 203

// showsHDR reports whether the display is brighter than SDR white now.
func (s surface) showsHDR() bool { return s.white > 0 && s.peak > s.white*1.05 }

// output is how to fill an HDR surface: the brightness its 1.0 stands
// for in the video, and the video's highest that the display reaches.
func (s surface) output() (white, peak float64) {
	if s.space == giode.GPUColorSCRGB {
		// In cd/m²: the video's brightness is shown as it is.
		return 80, float64(s.peak)
	}
	// 1.0 is SDR white, however bright that is: the video's goes there.
	return bt2408White, bt2408White * float64(s.peak) / float64(s.white)
}

// differs reports a change worth telling mpv of. macOS moves the peak
// in small steps as the display's brightness changes.
func (s surface) differs(o surface) bool {
	moved := func(a, b float32) bool { return math.Abs(float64(a-b)) > 0.02*float64(max(a, b)) }
	return s.hdr != o.hdr || s.space != o.space || moved(s.white, o.white) || moved(s.peak, o.peak)
}

// wantHDR decides on the surface for what's playing; on is the present
// one. It changes only on what's certain. Between files and while video is
// held nothing is known about the picture, and once on, a display that
// stops showing HDR is no reason to interrupt the video: it's tone mapped.
func wantHDR(st *player.State, s surface, on bool) bool {
	if st.Idle {
		return false
	}
	if st.Loading || len(st.Tracks) == 0 {
		return on
	}
	video := false
	for _, t := range st.Tracks {
		video = video || t.Kind == player.Video && !t.AlbumArt
	}
	isHDR, known := st.IsHDR()
	switch {
	case !video:
		return false
	case !known:
		return on
	}
	return isHDR && (on || s.showsHDR())
}

// updateHDR asks for the surface that suits what's playing.
func (a *App) updateHDR() {
	h := &a.hdr
	if a.player.Held() || !a.ready {
		return // surfaceDrawn looks again
	}
	want := a.settings.Bool(settings.KeyHDROutput) && !h.failed && !a.casting() &&
		wantHDR(&a.player.State, h.surface, h.asked)
	if want == h.asked {
		return
	}
	h.asked = want
	if want != h.surface.hdr {
		a.player.HoldVideo()
		a.switching.Store(switchFrames)
	}
	a.g.SetHDR(want)
	a.dirty = true
}

// surfaceDrawn follows the surface drawVideo last drew to, and its
// display. switched ends a change asked for, whether or not it came.
func (a *App) surfaceDrawn(s surface, switched bool) {
	h := &a.hdr
	h.surface = s
	a.applyOutput()
	if switched {
		a.player.RestoreVideo()
	}
	a.updateHDR()
	a.dirty = true
}

// applyOutput makes mpv's picture suit the surface.
func (a *App) applyOutput() {
	s := a.hdr.surface
	if !s.hdr {
		a.player.SetSDROutput()
		a.hdrReady.Store(false)
		return
	}
	_, peak := s.output()
	if v := a.settings.Float(settings.KeyHDRPeak); v > 0 {
		peak = v
	}
	a.player.SetHDROutput(peak)
	a.hdrReady.Store(true)
}

// hdrFailed goes back to the usual surface for good.
func (a *App) hdrFailed(err error) {
	if a.hdr.failed {
		return
	}
	a.hdr.failed = true
	a.appendLog("error", "render", "HDR output: "+err.Error())
	a.updateHDR()
}

// hdrInfo is the statistics panel's line about HDR output, for HDR video.
func (a *App) hdrInfo() [][2]string {
	if isHDR, _ := a.player.State.IsHDR(); !isHDR {
		return nil
	}
	v := tr("Off, tone mapped")
	if s := a.hdr.surface; s.hdr {
		_, peak := s.output()
		v = fmt.Sprintf("%.0f nits", peak)
	}
	return [][2]string{{"HDR output", v}}
}

// The rest runs on the render thread.

// followSurface tells the UI goroutine about the surface when it
// changes, or once one asked for has had time to appear.
func (a *App) followSurface(t giode.GPUTarget) {
	s := surface{hdr: t.HDR, space: t.ColorSpace, white: t.SDRWhite, peak: t.PeakBrightness}
	switched := false
	if n := a.switching.Load(); n > 0 {
		switched = s.hdr != a.drawn.hdr || n == 1
		if switched {
			a.switching.Store(0)
		} else {
			a.switching.Store(n - 1)
			a.g.Invalidate()
		}
	}
	if switched || s.differs(a.drawn) {
		if s.hdr != a.drawn.hdr {
			// mpv's output is for the other surface until surfaceDrawn.
			a.hdrReady.Store(false)
		}
		a.drawn = s
		a.Post(func() { a.surfaceDrawn(s, switched) })
	}
}

// renderHDR draws mpv's picture to an HDR surface.
func (a *App) renderHDR(t giode.GPUTarget) error {
	if !a.hdrReady.Load() {
		return nil // black for a frame, rather than wrong colors
	}
	if a.converter == nil {
		c, err := hdr.NewConverter(t.GetProcAddress)
		if err != nil {
			a.Post(func() { a.hdrFailed(err) })
			return nil
		}
		a.converter = c
	}
	fbo, err := a.converter.Framebuffer(image.Pt(t.Size.X, t.Size.Y))
	if err != nil {
		a.Post(func() { a.hdrFailed(err) })
		return nil
	}
	if err := a.rend.Render(fbo, hdr.TextureFormat, t.Size.X, t.Size.Y, true); err != nil {
		return err
	}
	white, _ := a.drawn.output()
	a.converter.Draw(int(t.Framebuffer), white)
	return nil
}
