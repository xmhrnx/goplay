package app

import (
	"github.com/mehran9675/goplay/internal/selfupdate"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"github.com/mehran9675/goplay/internal/settings"
)

func (p *prefsView) pageRows() []elements.Element {
	var rows []elements.Element
	for i := range settings.Defs {
		d := &settings.Defs[i]
		if d.Section == p.page {
			rows = append(rows, p.controls[d.Key].row(p.u.a.settings.Get(d.Key)))
		}
	}
	if p.page == settings.Sections[0] {
		rows = append(rows, selfupdate.Updates.Panel())
	}
	return rows
}
