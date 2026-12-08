package player

import "math"

// Audio.

// SetVolume sets the volume in percent (up to volume-max).
func (p *Player) SetVolume(v float64) {
	limit := p.State.VolumeMax
	if limit <= 0 {
		limit = 100
	}
	p.setDouble("volume", math.Max(0, math.Min(limit, v)))
}

// SetMute mutes or unmutes.
func (p *Player) SetMute(m bool) { p.setFlag("mute", m) }

// SetAudioDelay sets the audio delay in seconds (positive delays it).
func (p *Player) SetAudioDelay(d float64) { p.setDouble("audio-delay", d) }
