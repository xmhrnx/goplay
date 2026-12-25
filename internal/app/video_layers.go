package app

import (
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func (v *videoArea) idle() bool { return !v.u.a.casting() && v.u.a.player.State.Idle }

func (v *videoArea) finished() bool {
	return !v.u.a.casting() && !v.u.a.player.State.Idle && !v.u.a.player.Held() && v.u.a.finished()
}

func (v *videoArea) audioOnly() bool {
	a := v.u.a
	st := &a.player.State
	return !a.casting() && !st.Idle && !st.Loading && !st.HasVideo() && !a.player.Held() && !a.finished()
}

func (v *videoArea) waiting() bool {
	st := &v.u.a.player.State
	return (st.Loading || st.Buffering) && !st.Idle && !v.u.a.casting()
}

func (v *videoArea) dropping() bool {
	d, ok := v.u.a.g.FileDrag()
	return ok && d.Kind != giode.FileDragLeave
}

func (u *ui) flashVisible() bool {
	if u.flash != "" && time.Since(u.flashAt) >= flashDuration {
		u.flash = ""
	}
	return u.flash != ""
}

func (u *ui) messageVisible() bool {
	if u.osdText != "" && !time.Now().Before(u.osdUntil) {
		u.osdText = ""
	}
	return u.osdText != ""
}

func (u *ui) flashStyle() styles.Styles {
	f := float32(time.Since(u.flashAt)) / float32(flashDuration)
	return styles.Styles{Background: "#00000080", BorderRadius: 40, Padding: properties.UniformInset(18), Opacity: properties.Opacity(max(0.01, 1-f)), Transform: properties.Transform{ScaleX: 1 + f*0.3, ScaleY: 1 + f*0.3}}
}
