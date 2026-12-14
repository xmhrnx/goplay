package app

import (
	"image"
	"time"

	"github.com/mehran9675/goplay/internal/settings"
)

// beginFrame records the frame's size and refreshes what depends on
// time.
func (u *ui) beginFrame(fb image.Point, scale float32) {
	u.fb, u.scale = fb, scale
	// Inputs, the language picker and device lists can show any script.
	d := u.dialogs
	if d.settings.open || d.url.open || d.net.open || d.cast.open || d.log.open || d.palette.open {
		u.a.fonts.LoadScripts()
	}
	st := &u.a.player.State
	u.a.fonts.ForText(st.Title, st.Path, u.osdText)

	if u.overlay() {
		u.videoRect = image.Rectangle{Max: fb}
	} else {
		u.videoRect = image.Rect(0, 0, fb.X, fb.Y-u.barHeightPx())
	}
	if u.infoOpen && !time.Now().Before(u.infoNext) {
		u.infoRows = u.a.player.MediaInfo()
		for _, row := range u.infoRows {
			u.a.fonts.ForText(row[1])
		}
		u.infoNext = time.Now().Add(time.Second)
	}
	u.a.vrTick()
}

// nextTimer is the next moment the UI changes on its own.
func (u *ui) nextTimer() time.Time {
	var next time.Time
	consider := func(t time.Time) {
		if !t.IsZero() && t.After(time.Now().Add(-time.Second)) && (next.IsZero() || t.Before(next)) {
			next = t
		}
	}
	if u.osdText != "" {
		consider(u.osdUntil)
	}
	if u.flash != "" {
		consider(u.flashAt.Add(flashDuration))
	}
	if u.infoOpen {
		consider(u.infoNext)
	}
	if u.overlay() && !u.cursorHidden {
		consider(u.lastMove.Add(u.hideDelay()))
	}
	consider(u.a.vrTimer())
	return next
}

func (u *ui) hideDelay() time.Duration {
	s := u.a.settings.Float(settings.KeyHideDelay)
	if s <= 0 {
		s = 2
	}
	return time.Duration(s * float64(time.Second))
}
