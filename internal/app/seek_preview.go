package app

import (
	"image"

	"gioui.org/layout"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"github.com/mehran9675/goplay/internal/player"
)

// preview shows the time (and chapter) under the pointer above the bar.
func (s *seekBar) preview(gtx layout.Context, t float64, x float32) {
	label := player.FormatTime(t)
	if !s.u.a.casting() {
		st := &s.u.a.player.State
		if i := st.ChapterAt(t); i >= 0 && st.Chapters[i].Title != "" {
			label = st.Chapters[i].Title + " · " + label
		}
	}
	s.u.a.fonts.ForText(label)
	origin := elements.AbsolutePosition()
	anchor := image.Pt(origin.X+int(x)-gtx.Dp(40), origin.Y-gtx.Dp(38))
	box := seekPreview(label)
	elements.RegisterPortal(gtx, anchor, func() elements.Element {
		// Portals get the whole window as their minimum; hug the label.
		return elements.Raw(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return box.Layout(gtx)
		})
	})
}
