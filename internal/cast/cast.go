// Package cast plays media on network devices: Chromecasts (Google Cast
// protocol) and DLNA/UPnP media renderers (smart TVs, game consoles,
// receivers). It discovers devices on the local network, serves local
// files to them over HTTP (converting what they can't play with FFmpeg),
// and controls playback.
package cast

import (
	"context"
	"errors"
	"io"
	"sort"
	"strings"
	"sync"
	"time"
)

// State is a device's playback state.
type State string

// The states a device reports.
const (
	// StateIdle is a device with nothing loaded.
	StateIdle State = "idle"
	// StateLoading is a device fetching media it was just given.
	StateLoading State = "loading"
	// StatePlaying is a device playing.
	StatePlaying State = "playing"
	// StatePaused is a device paused.
	StatePaused State = "paused"
	// StateBuffering is a device waiting for data before it plays on.
	StateBuffering State = "buffering"
	// StateStopped is a device that finished or was stopped.
	StateStopped State = "stopped"
)

// Status is what a device reports.
type Status struct {
	State              State
	Position, Duration float64
	Volume             float64 // 0 to 1, -1 when unknown
	Muted              bool
}

// Media is what to play on a device.
type Media struct {
	URL         string // reachable by the device
	Title       string
	ContentType string  // MIME type
	Start       float64 // seconds
	Duration    float64 // seconds, when known
	// Subtitles is a WebVTT URL, or "".
	Subtitles    string
	SubtitleLang string
}

// Device is a cast target.
type Device interface {
	ID() string
	Name() string
	// Kind is "Chromecast" or "DLNA".
	Kind() string
	// Model describes the hardware, when the device says.
	Model() string

	Load(ctx context.Context, m Media) error
	Play() error
	Pause() error
	Seek(seconds float64) error
	Stop() error
	SetVolume(level float64) error
	// Status asks the device for its current state.
	Status(ctx context.Context) (Status, error)
	Close() error
}

// ErrUnsupported is returned for controls a device doesn't offer.
var ErrUnsupported = errors.New("cast: not supported by this device")

// Discover looks for devices of every supported kind until ctx ends,
// calling found (from a background goroutine) for each new one.
func Discover(ctx context.Context, found func(Device)) {
	var (
		mu   sync.Mutex
		seen = map[string]bool{}
	)
	report := func(d Device) {
		mu.Lock()
		defer mu.Unlock()
		if seen[d.ID()] {
			// A duplicate was never connected: closing it releases
			// nothing that could fail.
			_ = d.Close()
			return
		}
		seen[d.ID()] = true
		found(d)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	// Discovery is best effort: a kind of device whose search can't start
	// (no usable network adapter) is simply not found, and the devices
	// that are found are all the caller can be given.
	go func() { defer wg.Done(); _ = discoverChromecasts(ctx, report) }()
	go func() { defer wg.Done(); _ = discoverDLNA(ctx, report) }()
	wg.Wait()
}

// SortDevices orders devices by name.
func SortDevices(ds []Device) {
	sort.Slice(ds, func(i, j int) bool {
		return strings.ToLower(ds[i].Name()) < strings.ToLower(ds[j].Name())
	})
}

// requestTimeout bounds every network request to a device.
const requestTimeout = 8 * time.Second

// closeQuietly closes c where a failed close can't be acted on: a
// response body or file already read, or a socket the caller is done
// with.
func closeQuietly(c io.Closer) { _ = c.Close() }
