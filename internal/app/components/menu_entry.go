package components

import "github.com/xmhrnx/giode/v2/ui/components/menu"

// Entry describes a menu row or a dynamic group such as the active tracks.
// The check and radio callbacks remain live while the menu is open.
type Entry func(*menu.Menu)

func populate(m *menu.Menu, entries []Entry) *menu.Menu {
	for _, add := range entries {
		add(m)
	}
	return m
}

func Submenu(label string, child *menu.Menu) Entry {
	return func(m *menu.Menu) { m.SubMenu(label, child) }
}

func Option(label string, onClick func()) Entry {
	return func(m *menu.Menu) { m.Item(label, onClick) }
}

func Separator() Entry { return func(m *menu.Menu) { m.Separator() } }

// When groups conditional menu entries. Gox's <visible> works on
// layout elements, while menu rows configure an existing menu.
func When(show bool, children ...Entry) Entry {
	return func(m *menu.Menu) {
		if show {
			populate(m, children)
		}
	}
}
