package app

import (
	"image"
	"math"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
)

// seekBar is the timeline: what's played, what's buffered, chapter
// marks and an A-B loop, with a preview of the time (and chapter) under
// the pointer. Dragging seeks to keyframes as it goes and lands exactly
// where it's released.
type seekBar struct {
	u        *ui
	drag     gesture.Drag
	hovered  bool
	hoverX   float32
	dragging bool
	dragFrac float64
	lastSeek time.Time
}

// seekInterval paces seeks while dragging.
const seekInterval = 60 * time.Millisecond

// Layout handles the pointer over the bar and draws it.
func (s *seekBar) Layout(gtx layout.Context) layout.Dimensions {
	pos, dur := s.u.a.timeline()
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(22))
	pad := float32(gtx.Dp(6))
	g := seekGeometry{pad: pad, span: float32(size.X) - 2*pad, dur: dur}

	area := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, s)
	s.drag.Add(gtx.Ops)
	if dur > 0 {
		pointer.CursorPointer.Add(gtx.Ops)
	}
	kit.BlockDragHere(gtx)
	s.updateHover(gtx)
	s.updateDrag(gtx, g)
	area.Pop()
	if s.dragging {
		kit.MarkLive()
	}

	s.draw(gtx, size.Y, g, pos)
	return layout.Dimensions{Size: size}
}

// seekGeometry maps between times, fractions of the duration and x
// positions on the bar.
type seekGeometry struct {
	pad  float32 // space at each end, for the knob
	span float32 // the track's length
	dur  float64
}

// fracAt is the fraction of the duration at x, clamped to the track.
func (g seekGeometry) fracAt(x float32) float64 {
	return math.Max(0, math.Min(1, float64((x-g.pad)/g.span)))
}

// x is where time t lies on the track.
func (g seekGeometry) x(t float64) float32 {
	if g.dur <= 0 {
		return g.pad
	}
	return g.pad + g.span*float32(math.Max(0, math.Min(1, t/g.dur)))
}

// updateHover follows the pointer for the knob and the time preview.
func (s *seekBar) updateHover(gtx layout.Context) {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: s, Kinds: pointer.Move | pointer.Enter | pointer.Leave | pointer.Cancel})
		if !ok {
			return
		}
		if e, ok := ev.(pointer.Event); ok {
			switch e.Kind {
			case pointer.Leave, pointer.Cancel:
				s.hovered = false
			default:
				s.hovered = true
				s.hoverX = e.Position.X
			}
		}
	}
}

// updateDrag seeks as the bar is pressed and dragged: to keyframes,
// paced by seekInterval, while dragging, and exactly on release.
func (s *seekBar) updateDrag(gtx layout.Context, g seekGeometry) {
	a := s.u.a
	for {
		e, ok := s.drag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			return
		}
		if g.dur <= 0 {
			continue
		}
		s.hoverX = e.Position.X
		switch e.Kind {
		case pointer.Press:
			s.dragging = true
			s.dragFrac = g.fracAt(e.Position.X)
			a.seekFraction(s.dragFrac, false)
			s.lastSeek = time.Now()
		case pointer.Drag:
			s.dragFrac = g.fracAt(e.Position.X)
			if time.Since(s.lastSeek) >= seekInterval {
				a.seekFraction(s.dragFrac, false)
				s.lastSeek = time.Now()
			}
		case pointer.Release:
			s.dragFrac = g.fracAt(e.Position.X)
			a.seekFraction(s.dragFrac, true)
			s.dragging = false
		case pointer.Cancel:
			s.dragging = false
		default:
			// A drag gesture reports no other kinds.
		}
	}
}
