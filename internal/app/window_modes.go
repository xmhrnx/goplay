package app

import (
	"errors"
	"image"

	gioapp "gioui.org/app"
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/goplay/internal/app/theme"
	"github.com/mehran9675/goplay/internal/settings"
)

// Window modes.

// pipWidth is the picture-in-picture window's width in dp, and pipMargin
// its distance from the screen's edges.
const pipWidth, pipMargin = 420, 16

// maxFit is the share of the screen's work area sizeToVideo fills at
// most, and maxFitW, maxFitH the limit in dp where the screen's size
// isn't known (Wayland).
const (
	maxFit           = 0.9
	maxFitW, maxFitH = 1280, 800
)

func (a *App) setFullscreen(on bool) {
	if a.ui.pip && on {
		a.togglePiP()
	}
	a.g.SetFullscreen(on)
	a.dirty = true
}

// keepSystemTitleBar asks for the system's title bar again once the
// first frame is on screen. On macOS Gio learns that the window has one
// only when it draws; a window option set before then (the title, a
// size) is applied as if it had none, and Gio draws a title bar of its
// own instead - blue, with Windows' buttons.
func (a *App) keepSystemTitleBar() {
	a.g.Window().Option(gioapp.Decorated(true))
}

// toggleMaximize maximizes the window or restores it, leaving
// fullscreen or picture in picture first.
func (a *App) toggleMaximize() {
	if a.ui.pip {
		a.togglePiP()
	}
	if a.g.Fullscreen() {
		a.setFullscreen(false)
		return
	}
	a.g.ToggleMaximize()
}

// setOnTop keeps the window above others, or not.
func (a *App) setOnTop(on bool) {
	a.g.SetAlwaysOnTop(on)
}

// togglePiP shrinks the window to a small always-on-top player in the
// screen's bottom right corner, or brings it back.
func (a *App) togglePiP() {
	u := a.ui
	if u.pip {
		u.pip = false
		a.setOnTop(u.pipWasOnTop)
		a.g.SetSize(int(u.pipRestore.Width+0.5), int(u.pipRestore.Height+0.5))
		if u.pipHadFrame {
			a.logWindowPlacement(a.g.SetPosition(u.pipRestore.X, u.pipRestore.Y))
		}
		return
	}
	if a.g.Fullscreen() {
		a.g.SetFullscreen(false)
	}
	if a.g.Maximized() {
		a.g.Unmaximize()
	}
	u.pip = true
	sz := a.windowSizeDp()
	u.pipRestore = giode.Rect{Width: float32(sz.X), Height: float32(sz.Y)}
	if f, err := a.g.Frame(); err == nil {
		u.pipRestore.X, u.pipRestore.Y = f.X, f.Y
		u.pipHadFrame = true
	} else {
		u.pipHadFrame = false
	}
	u.pipWasOnTop = a.g.AlwaysOnTop()
	w, h := pipWidth, pipWidth*9/16
	if st := &a.player.State; st.VideoW > 0 && st.VideoH > 0 {
		h = w * st.VideoH / st.VideoW
	}
	a.setOnTop(true)
	a.g.SetSize(w, h)
	// Where windows can't be placed (Wayland), it stays where it is.
	a.logWindowPlacement(a.g.MoveTo(giode.CornerBottomRight, pipMargin))
}

// logWindowPlacement logs a failure to move the window. Systems that
// place windows themselves (Wayland) don't count: the window just stays
// where it is.
func (a *App) logWindowPlacement(err error) {
	if err != nil && !errors.Is(err, giode.ErrNotSupported) {
		a.appendLog("error", "goplay", "moving the window: "+err.Error())
	}
}

// windowSizeDp is the window's size in dp.
func (a *App) windowSizeDp() image.Point {
	s := a.ui.scale
	if s <= 0 {
		s = 1
	}
	return image.Pt(int(float32(a.winSize.X)/s+0.5), int(float32(a.winSize.Y)/s+0.5))
}

// sizeToVideo fits the window to the video when a new one starts,
// leaving room for the bars around it.
func (a *App) sizeToVideo() {
	st := &a.player.State
	if !a.settings.Bool(settings.KeyResizeToVideo) || st.VideoW <= 0 || st.VideoH <= 0 ||
		a.g.Maximized() || a.g.Fullscreen() || a.ui.pip {
		return
	}
	// One video pixel per screen pixel, in dp.
	s := a.ui.scale
	if s <= 0 {
		s = 1
	}
	chrome := theme.ControlBarH
	maxW, maxH := float32(maxFitW), float32(maxFitH)
	if sc, err := a.g.Screen(); err == nil && sc.WorkArea.Width > 0 {
		maxW, maxH = sc.WorkArea.Width*maxFit, sc.WorkArea.Height*maxFit
	}
	w, h := float32(st.VideoW)/s, float32(st.VideoH)/s
	if f := min(maxW/w, (maxH-float32(chrome))/h, 1); f < 1 {
		w, h = w*f, h*f
	}
	a.g.SetSize(max(int(w), 480), max(int(h), 270)+chrome)
}
