package app

import "image/color"

// timeline is the position and duration to show: of the cast device
// while casting, of local playback otherwise.
func (a *App) timeline() (pos, dur float64) {
	if a.casting() {
		return a.cast.status.Position, a.cast.status.Duration
	}
	return a.player.State.Position, a.player.State.Duration
}

// seekFraction seeks to a fraction of the duration; exact lands on the
// exact frame.
func (a *App) seekFraction(f float64, exact bool) {
	if a.casting() {
		if exact {
			a.castSeek(f * a.cast.status.Duration)
		}
		return
	}
	a.player.SeekFraction(f, exact)
}

// rgba is the color 0xRRGGBB with the given alpha.
func rgba(rgb uint32, alpha uint8) color.NRGBA {
	return color.NRGBA{R: uint8(rgb >> 16 & 0xff), G: uint8(rgb >> 8 & 0xff), B: uint8(rgb & 0xff), A: alpha}
}
