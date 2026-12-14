package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/button"
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/components/slider"
	"github.com/xmhrnx/giode/v2/ui/components/tooltip"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

// controlBar is the bottom bar: the timeline, then transport and volume
// on the left and the media controls on the right.
type controlBar struct {
	icons map[*iconbutton.Button]barIcon
	u     *ui
	seek  *seekBar
	vol   *slider.Slider

	prev, play, next, mute              *iconbutton.Button
	normalize, night                    *iconbutton.Button
	subs, audio, cast, list, more, full *iconbutton.Button
	speed                               *button.Button
	timeToggle                          *elements.Pressable
	subsA, audioA, speedA, castA, moreA *anchor
	tips                                map[*iconbutton.Button]*tooltip.Tooltip
	tipText                             map[*iconbutton.Button]func() string
}

// effectsMinWidth is how wide in dp the bar must be to show the audio
// effect buttons as well; narrower, they'd push the bar's last buttons
// off its edge (the audio menu still has them).
const effectsMinWidth = 760

// busy reports whether the user is operating the bar (keep it shown).
func (b *controlBar) busy() bool { return b.seek.dragging || b.vol.Dragging() }

func (b *controlBar) playClick() {
	a := b.u.a

	if a.player.State.Idle {
		a.openFileDialog()
		return
	}
	a.togglePause()
}

func (b *controlBar) volumeChange(v float32) {
	a := b.u.a

	if a.casting() {
		a.castVolume(float64(v))
		return
	}
	volMax := a.player.State.VolumeMax
	if volMax <= 0 {
		volMax = 100
	}
	a.setVolume(float64(v) * volMax)
}
