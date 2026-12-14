package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/menu"
)

func (u *ui) recentItems(m *menu.Menu) {
	a := u.a

	items := a.history.First(12)
	if len(items) == 0 {
		m.DisabledItem(tr("Nothing yet"))
		return
	}
	for _, r := range items {
		path := r.Path
		a.fonts.ForText(r.Name())
		m.Item(ellipsize(r.Name(), 48), func() { a.openItems([]string{path}, false) })
	}
	m.Separator()
	m.Item(tr("Clear Recent"), a.clearHistory)
}
