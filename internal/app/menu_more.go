package app

import "github.com/xmhrnx/giode/ui/components/menu"

// moreMenu is the bar's overflow: the less frequent controls, and the
// whole app for anyone who doesn't know about right-clicking.
func (u *ui) moreMenu() *menu.Menu {
	m := newMenu()
	m.SubMenu(tr("Open"), u.openMenu())
	if !u.a.player.State.Idle {
		m.SubMenu(tr("Playback"), u.playbackMenu())
		m.SubMenu(tr("Video"), u.videoMenu())
		m.SubMenu(tr("3D & 360°"), u.stereoMenu())
		m.Separator()
		u.items(m, "screenshot", "info", "pip")
	}
	m.Separator()
	u.items(m, "settings", "shortcuts", "palette", "-", "log", "config_folder", "about", "-", "quit")
	return m
}
