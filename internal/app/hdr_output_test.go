package app

import (
	"math"
	"testing"

	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/goplay/internal/player"
)

func TestWantHDR(t *testing.T) {
	video := []player.Track{{Kind: player.Video}, {Kind: player.Audio}}
	hdrDisplay, sdrDisplay := surface{white: 200, peak: 1000}, surface{white: 200, peak: 200}
	for _, c := range []struct {
		name  string
		state player.State
		s     surface
		on    bool
		want  bool
	}{
		{"HDR10", player.State{Tracks: video, Gamma: "pq"}, hdrDisplay, false, true},
		{"HLG", player.State{Tracks: video, Gamma: "hlg"}, hdrDisplay, false, true},
		{"SDR video", player.State{Tracks: video, Gamma: "bt.1886"}, hdrDisplay, true, false},
		{"SDR display", player.State{Tracks: video, Gamma: "pq"}, sdrDisplay, false, false},
		{"unknown display", player.State{Tracks: video, Gamma: "pq"}, surface{}, false, false},
		{"display dimmed while on", player.State{Tracks: video, Gamma: "pq"}, sdrDisplay, true, true},
		{"nothing decoded yet, on", player.State{Tracks: video}, hdrDisplay, true, true},
		{"nothing decoded yet, off", player.State{Tracks: video}, hdrDisplay, false, false},
		{"next file loading", player.State{Loading: true, Tracks: video, Gamma: "bt.1886"}, hdrDisplay, true, true},
		{"music", player.State{Tracks: []player.Track{{Kind: player.Audio}, {Kind: player.Video, AlbumArt: true}}}, hdrDisplay, true, false},
		{"idle", player.State{Idle: true, Gamma: "pq"}, hdrDisplay, true, false},
	} {
		if got := wantHDR(&c.state, c.s, c.on); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSurfaceOutput(t *testing.T) {
	for _, c := range []struct {
		name, goos  string
		s           surface
		white, peak float64
	}{
		// SDR white is the video's 203 cd/m², at any brightness.
		{"linear", "linux", surface{space: giode.GPUColorLinear, white: 100, peak: 500}, 203, 1015},
		// macOS puts 100 cd/m² there.
		{"macOS", "darwin", surface{space: giode.GPUColorLinear, white: 203, peak: 1015}, 100, 500},
		// scRGB is absolute.
		{"scRGB", "windows", surface{space: giode.GPUColorSCRGB, white: 240, peak: 600}, 80, 600},
	} {
		white, peak := c.s.output(c.goos)
		if white != c.white || math.Abs(peak-c.peak) > 0.01 {
			t.Errorf("%s: white %v, peak %v, want %v, %v", c.name, white, peak, c.white, c.peak)
		}
	}
}

func TestPeakMoved(t *testing.T) {
	for _, c := range []struct {
		from, to float64
		want     bool
	}{{500, 500, false}, {500, 540, false}, {500, 460, false}, {500, 600, true}, {500, 300, true}} {
		if got := peakMoved(c.from, c.to); got != c.want {
			t.Errorf("%v to %v: %v", c.from, c.to, got)
		}
	}
}
