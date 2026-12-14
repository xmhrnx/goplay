package app

import "time"

// modalOpen reports whether a dialog takes the keyboard.
func (u *ui) modalOpen() bool { return u.dialogs.anyOpen() }

// closeTopmost closes the innermost open thing; false if none was.
func (u *ui) closeTopmost() bool {
	switch {
	case u.menu != nil && u.menu.Opened():
		u.menu.Close()
	case u.dialogs.closeTop():
	case u.panelOpen:
		u.panelOpen = false
	case u.infoOpen:
		u.infoOpen = false
	default:
		return false
	}
	u.a.dirty = true
	return true
}

func (u *ui) togglePanel(tab int) {
	if u.panelOpen && u.panelTab == tab {
		u.panelOpen = false
		return
	}
	u.panelTab = tab
	u.panelOpen = true
	u.panel.opened()
}

func (u *ui) toggleInfo() {
	u.infoOpen = !u.infoOpen
	u.infoNext = time.Time{}
}

// fileLoaded resets per-file view state.
func (u *ui) fileLoaded() {
	u.a.Post(u.a.sizeToVideo)
	u.panel.scrollToCurrent()
}
