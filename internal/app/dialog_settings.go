package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/button"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/mehran9675/goplay/internal/settings"
)

// The settings dialog: a page per section from settings.Defs, each row a
// prefControl, plus the shortcut editor.

const shortcutsPage = "Shortcuts"

type prefsView struct {
	modal
	u        *ui
	page     string
	controls map[string]*prefControl
	scroll   *scroll.Scroll
	keys     *shortcutEditor

	done, reset, folder, mpvConf, inputConf *button.Button
}

// show opens the dialog at page, or where it was left for "".
func (p *prefsView) show(page string) {
	if page != "" {
		p.page = page
	}
	p.refresh()
	p.open = true
}

// close cancels recording a shortcut first, then closes.
func (p *prefsView) close() {
	if p.keys.capture != "" {
		p.keys.capture = ""
		return
	}
	p.open = false
}

// refresh reloads what changes while the dialog is closed: the audio
// devices and every value.
func (p *prefsView) refresh() {
	d := settings.Lookup(settings.KeyAudioDevice)
	p.controls[d.Key] = newPrefControl(p.u.a, d, p.u.a.audioDevices())
	p.sync()
}

// sync sets the controls from the stored values, except one in use.
func (p *prefsView) sync() {
	store := p.u.a.settings
	for key, c := range p.controls {
		c.sync(store.Get(key))
	}
}

func (p *prefsView) initControls(a *App) {
	for i := range settings.Defs {
		d := &settings.Defs[i]
		p.controls[d.Key] = newPrefControl(a, d, d.Options)
	}
}

func (a *App) resetPreferences() {
	a.settings.Reset()
	for i := range settings.Defs {
		a.applySetting(settings.Defs[i].Key)
	}
	a.toast(tr("Settings reset to their defaults"))
}
