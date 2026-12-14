package app

import (
	"image"
	"time"

	"gioui.org/f32"
	"gioui.org/gesture"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/drawer"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/giode/v2/ui/components/toaster"

	"github.com/mehran9675/goplay/internal/app/theme"
)

// ui is the view state: components created once and laid out every
// frame, and the transient state of the chrome (what's hovered, open,
// fading).
type ui struct {
	a *App

	fb        image.Point
	scale     float32
	videoRect image.Rectangle
	// marginTop and marginBottom are the video margins last sent to mpv.
	marginTop, marginBottom float64

	bar *controlBar

	// The control bar in overlay mode (fullscreen, picture in picture)
	// shows while the pointer is over its strip.
	bottomHover  gesture.Hover
	bottomShown  bool
	lastMove     time.Time
	lastPointer  f32.Point
	cursorHidden bool
	pointerTag   struct{}

	pip         bool
	pipRestore  giode.Rect // the window's place and size before, in dp
	pipHadFrame bool       // whether pipRestore's position is known
	pipWasOnTop bool

	video *videoArea

	menu *menu.Menu // the open context or popover menu

	panelOpen bool
	panelTab  int
	panel     *sidePanel
	drawer    *drawer.Drawer

	osdText  string
	osdLevel float64 // 0 to 1 for a level bar, -1 for none
	osdUntil time.Time
	flash    string
	flashAt  time.Time

	infoOpen bool
	infoRows [][2]string
	infoNext time.Time

	dialogs *dialogs

	toasts *toaster.Toaster

	// flipH and flipV mirror the picture (per file).
	flipH, flipV bool
}

func newUI(a *App) *ui {
	u := &ui{a: a, osdLevel: -1, lastMove: time.Now()}
	u.bar = newControlBar(u)
	u.video = newVideoArea(u)
	u.panel = newSidePanel(u)
	u.drawer = u.newDrawer()
	u.dialogs = newDialogs(u)
	u.toasts = newToasts()
	return u
}

// rebuildUI makes the interface again, as for a new language: its parts
// are made once with their text. Where the window and picture stand,
// and what's open, carry over.
func (a *App) rebuildUI() {
	old := a.ui
	u := newUI(a)
	u.fb, u.scale, u.videoRect = old.fb, old.scale, old.videoRect
	u.marginTop, u.marginBottom = old.marginTop, old.marginBottom
	u.lastMove, u.lastPointer = old.lastMove, old.lastPointer
	u.pip, u.pipRestore, u.pipHadFrame, u.pipWasOnTop = old.pip, old.pipRestore, old.pipHadFrame, old.pipWasOnTop
	u.panelOpen, u.panelTab = old.panelOpen, old.panelTab
	u.panel.tabs.SetSelected(old.panelTab)
	u.infoOpen = old.infoOpen
	u.flipH, u.flipV = old.flipH, old.flipV
	if old.dialogs.settings.open {
		u.dialogs.settings.show(old.dialogs.settings.page)
	}
	a.ui = u
}

func (u *ui) dp(v int) int { return int(float32(v)*u.scale + 0.5) }

func (u *ui) barHeightPx() int { return u.dp(theme.ControlBarH) }

// overlay reports whether the control bar floats over the video
// (fullscreen, picture in picture) rather than sitting below it. A
// maximized window keeps the system's title bar, and the bar below the
// video as in any other window.
func (u *ui) overlay() bool {
	return u.a.g.Fullscreen() || u.pip
}
