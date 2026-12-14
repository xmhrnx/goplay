package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/shortcut"
)

func (b *controlBar) setupTips() {
	a := b.u.a
	tip := func(btn *iconbutton.Button, text func() string) {
		b.tips[btn] = barTip(btn, text())
		b.tipText[btn] = text
	}
	key := func(title, id string) func() string {
		return func() string {
			if ks := a.actions.Keys(id); len(ks) > 0 {
				return title + "  " + shortcut.Format(ks[0])
			}
			return title
		}
	}
	tip(b.prev, key(tr("Previous"), "previous"))
	tip(b.next, key(tr("Next"), "next"))
	tip(b.play, func() string {
		if a.player.State.Idle {
			return tr("Open a file")
		}
		return key(tr("Play / Pause"), "play_pause")()
	})
	tip(b.mute, key(tr("Mute"), "mute"))
	tip(b.normalize, func() string { return onOff(tr("Even out loudness"), a.settings.Bool("normalize")) })
	tip(b.night, func() string { return onOff(tr("Night mode"), a.settings.Bool("night_mode")) })
	tip(b.subs, key(tr("Subtitles"), "subs_toggle"))
	tip(b.audio, func() string { return tr("Audio") })
	tip(b.cast, key(tr("Cast"), "cast"))
	tip(b.list, key(tr("Playlist"), "playlist"))
	tip(b.more, func() string { return tr("More") })
	tip(b.full, key(tr("Fullscreen"), "fullscreen"))

	// Keep the same anchor around each tooltip for the lifetime of the bar.
	b.subsA.el, b.audioA.el = b.tips[b.subs], b.tips[b.audio]
	b.castA.el, b.moreA.el = b.tips[b.cast], b.tips[b.more]
}
