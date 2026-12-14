package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"github.com/mehran9675/goplay/internal/player"
	"github.com/mehran9675/goplay/internal/settings"
)

func (u *ui) projectionsItems(m *menu.Menu) {
	a := u.a
	s := &a.stereo

	for _, p := range []struct {
		label  string
		proj   player.Projection
		stereo player.VRStereo
	}{
		{"360° video", player.ProjectionEquirect, player.VRMono},
		{"360° 3D, top and bottom", player.ProjectionEquirect, player.VRTopBottom},
		{"360° 3D, side by side", player.ProjectionEquirect, player.VRSideBySide},
		{"180° 3D (VR180)", player.ProjectionHalf, player.VRSideBySide},
		{"180° video", player.ProjectionHalf, player.VRMono},
		{"Fisheye 180° 3D", player.ProjectionFisheye, player.VRSideBySide},
		{"YouTube cubemap (EAC)", player.ProjectionEAC, player.VRMono},
	} {
		radio(m, tr(p.label), func() bool { return s.projection == p.proj && s.vrStereo == p.stereo }, func() { a.setProjection(p.proj, p.stereo) })
	}

}

func (u *ui) stereoViewsItems(m *menu.Menu) {
	a := u.a
	s := &a.stereo

	for _, o := range settings.StereoViews {
		v := player.StereoView(o.Value)
		radio(m, tr(o.Label), func() bool { return s.layout != player.Layout2D && s.view == v }, func() { a.setStereoView(v) })
	}

}

func (u *ui) stereoFormatsItems(m *menu.Menu) {
	a := u.a
	s := &a.stereo

	for _, l := range []struct {
		label  string
		layout player.StereoLayout
	}{
		{"Side by side (half width)", player.LayoutSBSHalf},
		{"Side by side (full width)", player.LayoutSBSFull},
		{"Side by side, right eye first", player.LayoutSBSHalfRight},
		{"Top and bottom (half height)", player.LayoutTBHalf},
		{"Top and bottom (full height)", player.LayoutTBFull},
		{"Top and bottom, right eye first", player.LayoutTBHalfRight},
	} {
		radio(m, tr(l.label), func() bool { return s.layout == l.layout }, func() { a.setStereoLayout(l.layout) })
	}

}

func (u *ui) stereoOptions(m *menu.Menu) {
	s := &u.a.stereo
	a := u.a
	radio(m, tr("Normal (2D)"), func() bool { return s.layout == player.Layout2D && s.projection == player.ProjectionFlat }, func() {
		a.setProjection(player.ProjectionFlat, "")
		a.setStereoLayout(player.Layout2D)
	})
}
