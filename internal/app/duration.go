package app

import (
	"github.com/mehran9675/goplay/internal/player"
	"github.com/mehran9675/goplay/internal/settings"
)

func (a *App) durationText() string {
	pos, dur := a.timeline()
	text := player.FormatTime(dur)
	if a.settings.Bool(settings.KeyRemainingTime) && dur > 0 {
		text = "−" + player.FormatTime(dur-pos)
	}
	if dur <= 0 {
		text = "--:--"
	}
	return text
}
