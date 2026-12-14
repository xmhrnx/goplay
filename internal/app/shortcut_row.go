package app

import (
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/shortcut"

	"github.com/mehran9675/goplay/internal/actions"
)

func (e *shortcutEditor) chips(act *actions.Action) []elements.Element {
	a := e.u.a
	keys := a.actions.Keys(act.ID)
	chips := []elements.Element{}
	for i, k := range keys {
		chips = append(chips, e.chip(act.ID, i, shortcut.Format(k)))
	}

	if len(keys) < 3 || e.capture == act.ID && e.captureIdx < 0 {
		chips = append(chips, e.chip(act.ID, -1, "+"))
	}
	return chips
}

func (e *shortcutEditor) reset(id string) {
	e.u.a.actions.SetCustom(id, nil)
	e.u.a.settings.SetKeys(id, nil)
}
