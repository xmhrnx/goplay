package app

import (
	"fmt"

	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"github.com/mehran9675/goplay/internal/settings"
)

func (u *ui) equalizerItems(m *menu.Menu) {
	a := u.a

	d := settings.Lookup("equalizer")
	for _, o := range d.Options {
		v := o.Value
		radio(m, tr(o.Label), func() bool { return a.settings.Get("equalizer") == v }, func() { a.setSetting("equalizer", v) })
	}

}

func (u *ui) audioOptions(m *menu.Menu) {
	a := u.a
	check(m, tr("Even Out Loudness"), func() bool { return a.settings.Bool("normalize") }, func() { a.toggleSetting("normalize", "Even out loudness") })
	check(m, tr("Night Mode"), func() bool { return a.settings.Bool("night_mode") }, func() { a.toggleSetting("night_mode", "Night mode") })
}

func (u *ui) audioDelay(m *menu.Menu) {
	a := u.a
	st := &a.player.State
	if st.AudioDelay != 0 {
		m.Item(tr("Reset Delay ({seconds} s)", "seconds", fmt.Sprintf("%+.1f", st.AudioDelay)), func() { a.player.SetAudioDelay(0); a.osd(tr("Audio delay 0")) })
	}
}
