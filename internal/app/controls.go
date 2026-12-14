package app

import (
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"

	"github.com/mehran9675/goplay/internal/app/theme"
	"github.com/mehran9675/goplay/internal/player"
)

func (b *controlBar) presentation(overlay bool) (styles.Styles, string, bool, bool) {
	b.refresh()
	a := b.u.a
	st := &a.player.State
	pos, _ := a.timeline()

	bg := styles.Styles{
		Width: -1, Height: -1,
		FlexDirection: properties.FlexDirectionColumn,
		Justify:       properties.JustifyCenter,
		Padding:       properties.Inset{Top: 6, Right: 14, Bottom: 10, Left: 14},
		Gap:           4,
		Background:    theme.Surface,
	}
	if overlay {
		bg.Background = ""
		bg.BackgroundGradient = properties.Linear(180, "#00000000", "#000000a6", "#000000e0")
		bg.Justify = properties.JustifyEnd
	}

	posText := "--:--"
	if !st.Idle || a.casting() {
		posText = player.FormatTime(pos)
	}
	var audio, subs bool
	for i := range st.Tracks {
		switch st.Tracks[i].Kind {
		case player.Audio:
			audio = true
		case player.Subtitle:
			subs = true
		}
	}
	return bg, posText, audio, subs
}
