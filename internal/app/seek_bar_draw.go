package app

import (
	"image"
	"image/color"
	"math"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/mehran9675/goplay/internal/player"
)

// draw paints the track, what's buffered, the A-B loop, what's played,
// the chapter marks and, while hovered or dragged, the knob and the
// time preview. h is the bar's height.
func (s *seekBar) draw(gtx layout.Context, h int, g seekGeometry, pos float64) {
	a := s.u.a
	active := s.hovered || s.dragging
	track := newSeekTrack(gtx, h, active)

	// What's left is dark and see-through, what's buffered a faint
	// white over it, and what's played white, so the three stand apart.
	track.fill(gtx, g.pad, g.pad+g.span, rgba(0x34343a, 0xcc))
	st := &a.player.State
	if !a.casting() {
		track.drawBuffered(gtx, g, st)
	}
	shown := pos
	if s.dragging {
		shown = s.dragFrac * g.dur
	}
	track.fill(gtx, g.pad, g.x(shown), rgba(0xffffff, 0xff))
	if !a.casting() && g.dur > 0 {
		track.drawChapterMarks(gtx, g, st.Chapters)
	}
	if active && g.dur > 0 {
		s.drawKnob(gtx, h, g, shown)
	}
}

// drawKnob paints the knob at the time shown while dragging, under the
// pointer otherwise, with the time preview above it.
func (s *seekBar) drawKnob(gtx layout.Context, h int, g seekGeometry, shown float64) {
	r := float32(gtx.Dp(7))
	cx := g.x(shown)
	if !s.dragging {
		cx = max(g.pad, min(g.pad+g.span, s.hoverX))
	}
	c := image.Rect(int(cx-r), int(float32(h)/2-r), int(cx+r), int(float32(h)/2+r))
	paint.FillShape(gtx.Ops, rgba(0xffffff, 0xff), clip.Ellipse(c).Op(gtx.Ops))
	s.preview(gtx, g.fracAt(cx)*g.dur, cx)
}

// seekTrack is the track's vertical extent: thicker while the bar is
// hovered or dragged.
type seekTrack struct {
	y, h float32
}

// newSeekTrack centers the track in a bar barH tall.
func newSeekTrack(gtx layout.Context, barH int, active bool) seekTrack {
	h := float32(gtx.Dp(4))
	if active {
		h = float32(gtx.Dp(6))
	}
	return seekTrack{y: (float32(barH) - h) / 2, h: h}
}

// fill paints the track from x0 to x1 in c, with rounded ends.
func (t seekTrack) fill(gtx layout.Context, x0, x1 float32, c color.NRGBA) {
	if x1 <= x0 {
		return
	}
	r := int(t.h / 2)
	rect := image.Rect(int(x0), int(t.y), int(math.Ceil(float64(x1))), int(t.y+t.h))
	paint.FillShape(gtx.Ops, c, clip.UniformRRect(rect, r).Op(gtx.Ops))
}

// drawBuffered paints what mpv has cached and the A-B loop.
func (t seekTrack) drawBuffered(gtx layout.Context, g seekGeometry, st *player.State) {
	for _, r := range st.CacheRanges {
		t.fill(gtx, g.x(r[0]), g.x(r[1]), rgba(0xffffff, 0x2a))
	}
	if !math.IsNaN(st.ABLoopA) {
		end := g.dur
		if !math.IsNaN(st.ABLoopB) {
			end = st.ABLoopB
		}
		t.fill(gtx, g.x(st.ABLoopA), g.x(end), rgba(0xf5a524, 0x90))
	}
}

// drawChapterMarks cuts small gaps in the track where chapters start,
// leaving out those at the very start and end.
func (t seekTrack) drawChapterMarks(gtx layout.Context, g seekGeometry, chapters []player.Chapter) {
	gap := float32(gtx.Dp(2))
	for _, c := range chapters {
		if c.Time <= 0.5 || c.Time >= g.dur-0.5 {
			continue
		}
		cx := g.x(c.Time)
		r := image.Rect(int(cx-gap/2), int(t.y-1), int(cx+gap/2), int(t.y+t.h+1))
		paint.FillShape(gtx.Ops, rgba(0x000000, 0xb0), clip.Rect(r).Op())
	}
}
