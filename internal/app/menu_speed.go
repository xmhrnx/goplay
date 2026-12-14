package app

import (
	"math"

	"github.com/xmhrnx/giode/v2/ui/components/menu"
)

func (u *ui) speedItems(m *menu.Menu) {
	a := u.a
	st := &a.player.State

	for _, s := range speedSteps {
		label := speedLabel(s)
		if s == 1 {
			label = tr("Normal")
		}
		radio(m, label, func() bool { return math.Abs(s-st.Speed) < 1e-6 }, func() { a.setSpeed(s) })
	}
}
