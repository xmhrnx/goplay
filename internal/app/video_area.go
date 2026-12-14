package app

import (
	"path/filepath"

	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"github.com/mehran9675/goplay/internal/player"
	"github.com/mehran9675/goplay/internal/settings"
)

// videoArea is the picture's rectangle: it takes clicks (pause,
// fullscreen, the context menu), the wheel and 360° dragging, and shows
// what goes over the video.
type videoArea struct {
	u     *ui
	press *elements.Pressable

	wheelTag struct{}
	vrDrag   gesture.Drag
	vrLast   f32.Point

	welcome *welcomeScreen
}

func newVideoArea(u *ui) *videoArea {
	v := &videoArea{u: u, welcome: newWelcomeScreen(u)}
	v.press = v.surface()
	return v
}

func (v *videoArea) Layout(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	dims := v.press.Layout(gtx)
	// The wheel and 360° dragging sit above the click area and pass
	// events through to it.
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &v.wheelTag)
	v.handleWheel(gtx)
	if v.u.a.vrActive() {
		v.vrDrag.Add(gtx.Ops)
		pointer.CursorGrab.Add(gtx.Ops)
		v.handleVRDrag(gtx)
	}
	pass.Pop()
	area.Pop()
	return dims
}

// displayTitle is the playing file's title, or its name.
func displayTitle(st *player.State) string {
	if st.Title != "" {
		return st.Title
	}
	return filepath.Base(st.Path)
}

func (v *videoArea) click(e elements.ClickEvent) {
	u := v.u
	a := u.a
	st := &a.player.State
	// OnClick sees every button; the right one opens the menu.
	if e.Button != elements.MousePrimary || st.Idle || a.vrActive() || u.modalOpen() {
		return
	}
	switch e.Clicks {
	case 1:
		if a.settings.Bool(settings.KeyClickToPause) {
			a.togglePause()
		}
	case 2:
		// The first click of the pair paused; undo it.
		if a.settings.Bool(settings.KeyClickToPause) {
			a.togglePause()
			u.flash = ""
		}
		a.setFullscreen(!a.g.Fullscreen())
	}
}

func (v *videoArea) contextClick(e elements.ClickEvent) {
	u := v.u
	u.openMenuAt(u.contextMenu(), u.videoRect.Min.Add(e.Position))
}
