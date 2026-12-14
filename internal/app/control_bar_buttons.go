package app

import (
	"math"

	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"

	"github.com/mehran9675/goplay/internal/app/theme"
	"github.com/mehran9675/goplay/internal/cast"
)

// refresh updates icons, labels and the volume slider from the state.
func (b *controlBar) refresh() {
	a := b.u.a
	st := &a.player.State
	playing := !st.Idle && !st.Paused
	icon := iconPlay
	switch {
	case a.casting():
		if s := a.cast.status.State; s == cast.StatePlaying || s == cast.StateBuffering || s == cast.StateLoading {
			icon = iconPause
		}
	case st.EOF && st.Paused:
		icon = "replay"
	case playing:
		icon = iconPause
	}
	b.setIcon(b.play, icon, theme.PlayIconSize, theme.OnLight)

	vol, volMax := st.Volume, st.VolumeMax
	if volMax <= 0 {
		volMax = 100
	}
	level := vol / volMax
	if a.casting() {
		level = math.Max(0, a.cast.status.Volume)
		vol = level * 100
	}
	mic := "volume-high"
	switch {
	case st.Muted || vol <= 0:
		mic = "volume-off"
	case vol < 50:
		mic = "volume-low"
	}
	b.setIcon(b.mute, mic, theme.IconSize, theme.Text)
	// The audio effects light up while on.
	effect := func(btn *iconbutton.Button, icon, setting string) {
		c := theme.Faint
		if a.settings.Bool(setting) {
			c = theme.Highlight
		}
		b.setIcon(btn, icon, theme.IconSize, c)
	}
	effect(b.normalize, "normalize", "normalize")
	effect(b.night, "night", "night_mode")
	if !b.vol.Dragging() {
		b.vol.SetValue(float32(level))
	}

	full := "fullscreen"
	if a.g.Fullscreen() {
		full = "fullscreen-exit"
	}
	b.setIcon(b.full, full, theme.IconSize, theme.Text)
	castIcon := "cast"
	if a.casting() {
		castIcon = "cast-on"
	}
	b.setIcon(b.cast, castIcon, theme.IconSize, theme.Text)
	b.speed.Label(speedLabel(st.Speed))
	for btn, t := range b.tips {
		t.SetContent(b.tipText[btn]())
	}
}

// Each button keeps only its current icon. Reconstructing all six
// dynamic icons at video frame rate needlessly invalidates their state.
type barIcon struct {
	name  string
	size  int
	color string
}

func (b *controlBar) setIcon(btn *iconbutton.Button, name string, size int, color string) {
	next := barIcon{name, size, color}
	if b.icons[btn] == next {
		return
	}
	if b.icons == nil {
		b.icons = make(map[*iconbutton.Button]barIcon, 6)
	}
	b.icons[btn] = next
	btn.Icon(next.element())
}
