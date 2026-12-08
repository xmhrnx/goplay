package player

import "strings"

// Detected is what a file's name (and picture shape) suggests about it.
type Detected struct {
	Layout     StereoLayout
	Projection Projection
	VRStereo   VRStereo
}

// DetectStereo guesses a file's 3D layout or 360° projection from the
// usual naming conventions ("Movie.3D.HSBS.mkv", "clip_360_TB.mp4",
// "VR180") and its size: a side-by-side picture twice as wide as usual
// is full width, otherwise half.
func DetectStereo(name string, w, h int) Detected {
	tokens := nameTokens(name)
	aspect := 0.0
	if h > 0 {
		aspect = float64(w) / float64(h)
	}

	sbs := tokens.has("sbs", "hsbs", "halfsbs", "fsbs", "fullsbs", "lr", "3dsbs")
	tb := tokens.has("tb", "tab", "htab", "ou", "hou", "overunder", "topbottom", "ftab", "fou", "3dou", "3dtab")

	switch {
	case tokens.has("180", "vr180", "180vr", "180x180"):
		return detectVR180(tokens, tb)
	case tokens.has("360", "vr360", "360vr", "equirect", "equirectangular", "eac"):
		return detectVR360(tokens, sbs, tb, aspect)
	case sbs:
		return Detected{Layout: sideBySideLayout(tokens, aspect)}
	case tb:
		return Detected{Layout: topBottomLayout(tokens, aspect)}
	}
	return Detected{}
}

// tokenSet is the lowercased words and numbers of a file name.
type tokenSet map[string]bool

// nameTokens splits name into its runs of letters and digits.
func nameTokens(name string) tokenSet {
	tokens := tokenSet{}
	for _, t := range strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	}) {
		tokens[t] = true
	}
	return tokens
}

// has reports whether any of ts is in the set.
func (s tokenSet) has(ts ...string) bool {
	for _, t := range ts {
		if s[t] {
			return true
		}
	}
	return false
}

// detectVR180 is a 180° file's projection: side by side unless named
// top and bottom.
func detectVR180(tokens tokenSet, tb bool) Detected {
	d := Detected{Projection: ProjectionHalf, VRStereo: VRSideBySide}
	if tb {
		d.VRStereo = VRTopBottom
	}
	if tokens.has("fisheye") {
		d.Projection = ProjectionFisheye
	}
	return d
}

// detectVR360 is a 360° file's projection: mono unless named stereo. A
// file only named 3D or stereo is top and bottom when its picture is
// tall enough for two stacked views.
func detectVR360(tokens tokenSet, sbs, tb bool, aspect float64) Detected {
	d := Detected{Projection: ProjectionEquirect, VRStereo: VRMono}
	if tokens.has("eac") {
		d.Projection = ProjectionEAC
	}
	switch {
	case tb || (aspect > 0 && aspect < 1.5 && tokens.has("3d", "stereo")):
		d.VRStereo = VRTopBottom
	case sbs:
		d.VRStereo = VRSideBySide
	}
	return d
}

// sideBySideLayout tells full from half side by side by name, or by a
// picture at least twice as wide as usual.
func sideBySideLayout(tokens tokenSet, aspect float64) StereoLayout {
	if tokens.has("fsbs", "fullsbs") || aspect >= 3 {
		return LayoutSBSFull
	}
	return LayoutSBSHalf
}

// topBottomLayout tells full from half top and bottom by name, or by a
// picture no wider than it is tall.
func topBottomLayout(tokens tokenSet, aspect float64) StereoLayout {
	if tokens.has("ftab", "fou") || (aspect > 0 && aspect <= 1) {
		return LayoutTBFull
	}
	return LayoutTBHalf
}
