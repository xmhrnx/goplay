package app

import (
	"fmt"

	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"github.com/mehran9675/goplay/internal/player"
)

func (u *ui) secondTracks(m *menu.Menu) {
	a := u.a
	st := &a.player.State
	subs := st.TracksOf(player.Subtitle)
	second := func(id int) func() bool {
		return func() bool {
			cur, ok := st.SecondarySubtitle()
			return ok == (id != 0) && (!ok || cur.ID == id)
		}
	}
	radio(m, tr("Off"), second(0), func() { a.player.SelectSecondarySubtitle(0) })
	for _, t := range subs {
		id := t.ID
		radio(m, ellipsize(t.Name(), 52), second(id), func() { a.player.SelectSecondarySubtitle(id) })
	}

}

func (u *ui) subtitlesDelay(m *menu.Menu) {
	a := u.a
	st := &a.player.State
	if st.SubDelay != 0 {
		m.Item(tr("Reset Delay ({seconds} s)", "seconds", fmt.Sprintf("%+.1f", st.SubDelay)), func() { a.player.SetSubDelay(0); a.osd(tr("Subtitle delay 0")) })
	}
}
