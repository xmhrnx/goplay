// Package player drives an mpv core for goplay: it configures mpv,
// mirrors the properties the UI shows into State, and offers typed
// commands for everything the UI does. It knows nothing about windows or
// widgets; the app renders the video (mpv.RenderContext) and draws the
// UI over it.
//
// Threading: Process and every command are called on the UI goroutine.
// mpv's own threads only call the wakeup function given to New, which
// must just wake that goroutine.
package player

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/mehran9675/goplay/internal/mpv"
)

// Option is an mpv option name and value.
type Option struct{ Name, Value string }

// Config configures a Player.
type Config struct {
	// Options are mpv options applied after goplay's base options,
	// typically from the user's settings.
	Options []Option
	// ConfigDir is where mpv reads mpv.conf, input.conf and scripts, and
	// writes resume data. Empty disables config files.
	ConfigDir string
	// LoadConfig loads mpv.conf, input.conf and scripts from ConfigDir.
	LoadConfig bool
	// Wakeup is called from mpv's threads when events are waiting. It
	// must only wake the UI goroutine, which then calls Process.
	Wakeup func()
	// LogLevel is mpv's log level for Log ("warn" if empty).
	LogLevel string
}

// Player is an mpv core with the state the UI shows.
type Player struct {
	h     *mpv.Handle
	State State

	// OnFileLoaded runs when a file starts playing; OnEndFile when one
	// ends, with the reason (mpv.EndEOF, mpv.EndError, ...) and error.
	OnFileLoaded func()
	// OnStartFile runs when mpv begins to open a file.
	OnStartFile func()
	OnEndFile   func(reason int, err error)
	// OnLog receives mpv's log messages at the configured level, and
	// the player's own warnings (prefix logPrefix) about mpv commands
	// and properties that failed where no caller gets the error.
	OnLog func(level, prefix, text string)

	filters map[string]string // labeled video filters goplay manages
	// hwdecSaved is the user's hardware decoding mode while goplay's
	// filters need decoded frames in system memory ("" when not
	// switched).
	hwdecSaved string
	// audioDevice is the output device the user chose ("auto" for the
	// default); devices is mpv's device list as last seen, "" before mpv
	// sent it. audioTrack is the audio track playing, or last playing before mpv
	// gave up on its output; 0 when the user turned audio off.
	audioDevice string
	devices     string
	audioTrack  int
	// sdrOutput are the outputOptions to go back to after SetHDROutput,
	// nil when it isn't in effect.
	sdrOutput map[string]string
	held      heldVideo
	wait      waiting
	// titles names items opened by address, which mpv would show as
	// the address (see Name).
	titles map[string]string

	wake chan struct{} // tests only: woken with the core
}

// OptionError lists options mpv rejected at startup. The player still
// works; those options have their defaults.
type OptionError struct{ Options []string }

// baseOptions are what goplay itself needs from mpv, set before the
// user's settings (which come after and can override most of these).
var baseOptions = []Option{
	// Video goes through the render API, drawn by the app.
	{"vo", "libmpv"},
	// The UI is goplay's own: no on-screen controller or OSD bar, and
	// no keyboard handling inside mpv (keys are forwarded on purpose).
	{"osc", "no"},
	{"osd-bar", "no"},
	{"input-default-bindings", "no"},
	{"input-vo-keyboard", "no"},
	// Stay on the last frame at the end of the last file instead of
	// going idle, so the picture doesn't vanish and Play replays.
	{"keep-open", "yes"},
	{"idle", "yes"},
	{"screenshot-template", "GoPlay-%F-%wH.%wM.%wS"},
	// Built-in scripts that goplay's own UI replaces. Older mpv
	// versions lack some of these options; they're skipped there.
	{"load-console", "no"},
	{"load-select", "no"},
	{"load-positioning", "no"},
	{"load-commands", "no"},
	{"load-context-menu", "no"},
}

// maxDecoderThreads limits decoding on the CPU. FFmpeg decodes a frame
// per thread, each holding its own pictures: at 4K 10-bit that's about
// 35 MB a thread, and mpv starts one per core, up to 16 (1,030 MB in
// all, against 670 MB with 6). Six cores decode 4K HEVC at about 100
// frames a second. Set vd-lavc-threads in mpv.conf for more.
const maxDecoderThreads = 6

// decoderOptions limit the decoder threads on a computer with cpus
// cores. mpv's own choice stands where it's no more than the limit.
func decoderOptions(cpus int) []Option {
	if cpus <= maxDecoderThreads {
		return nil
	}
	return []Option{{"vd-lavc-threads", strconv.Itoa(maxDecoderThreads)}}
}

// New creates and starts the mpv core.
func New(cfg Config) (*Player, error) {
	h, err := mpv.Create()
	if err != nil {
		return nil, err
	}
	p := &Player{h: h, filters: map[string]string{}, titles: map[string]string{}}
	p.State.ABLoopA, p.State.ABLoopB = math.NaN(), math.NaN()
	p.State.Idle = true
	p.State.Speed = 1
	p.State.Chapter = -1
	p.State.PlaylistPos = -1

	base := slices.Concat(baseOptions, platformOptions, decoderOptions(runtime.NumCPU()))
	if pics := picturesDir(); pics != "" {
		base = append(base, Option{"screenshot-dir", pics})
	}
	if cfg.ConfigDir != "" {
		base = append(base,
			Option{"config-dir", cfg.ConfigDir},
			Option{"watch-later-dir", filepath.Join(cfg.ConfigDir, "watch_later")},
		)
	}
	base = append(base, Option{"config", yesNo(cfg.LoadConfig && cfg.ConfigDir != "")})
	for _, o := range base {
		if err := h.SetOption(o.Name, o.Value); err != nil && o.Name == "vo" {
			h.Destroy()
			return nil, fmt.Errorf("mpv: %s=%s: %w", o.Name, o.Value, err)
		}
	}
	p.audioDevice = auto
	var bad []string
	for _, o := range cfg.Options {
		if o.Name == "audio-device" {
			p.audioDevice = o.Value
		}
		if err := h.SetOption(o.Name, o.Value); err != nil {
			// A bad saved value must not stop the player from starting:
			// mpv keeps its default and the caller is told.
			bad = append(bad, fmt.Sprintf("%s=%s: %v", o.Name, o.Value, err))
		}
	}
	if err := h.Initialize(); err != nil {
		h.Destroy()
		return nil, err
	}
	level := cfg.LogLevel
	if level == "" {
		level = "warn"
	}
	if err := h.RequestLog(level); err != nil {
		// Like a bad option: the player works, without mpv's log.
		bad = append(bad, fmt.Sprintf("log level %s: %v", level, err))
	}
	for i, o := range observed {
		if err := h.Observe(uint64(i+1), o.name, o.format); err != nil {
			// State would silently stop following the property.
			h.Destroy()
			return nil, fmt.Errorf("mpv: observe %s: %w", o.name, err)
		}
	}
	if cfg.Wakeup != nil {
		h.SetWakeupCallback(cfg.Wakeup)
	}
	if len(bad) > 0 {
		return p, &OptionError{Options: bad}
	}
	return p, nil
}

func (e *OptionError) Error() string {
	return "mpv rejected some settings: " + strings.Join(e.Options, "; ")
}

// Handle is the underlying mpv core, for rendering and for commands the
// Player doesn't wrap.
func (p *Player) Handle() *mpv.Handle { return p.h }

// Destroy stops mpv. Free the render context first.
func (p *Player) Destroy() { p.h.Destroy() }

// Errors from mpv commands and properties. Methods whose callers act on
// a failure return the error. The rest are the UI's fire-and-forget
// actions: a failed seek or property change is not fatal for a player,
// so it goes to OnLog as a warning instead of being dropped.

// logPrefix is the prefix of the player's own OnLog messages.
const logPrefix = "goplay"

// auto is mpv's value for "choose automatically" (audio-device,
// edition, hwdec).
const auto = "auto"

// report passes err, if any, to OnLog as a warning about what.
func (p *Player) report(what string, err error) {
	if err != nil && p.OnLog != nil {
		p.OnLog("warn", logPrefix, what+": "+err.Error())
	}
}

// command runs an mpv command, reporting a failure to OnLog.
func (p *Player) command(args ...string) {
	p.report(strings.Join(args, " "), p.h.Command(args...))
}

// setString sets a property, reporting a failure to OnLog.
func (p *Player) setString(name, value string) {
	p.report("set "+name+"="+value, p.h.SetString(name, value))
}

// setDouble sets a numeric property, reporting a failure to OnLog.
func (p *Player) setDouble(name string, v float64) {
	p.report("set "+name+"="+ftoa(v), p.h.SetDouble(name, v))
}

// setFlag sets a yes/no property, reporting a failure to OnLog.
func (p *Player) setFlag(name string, v bool) {
	p.report("set "+name+"="+yesNo(v), p.h.SetFlag(name, v))
}

// readList reports whether a list property was decoded. An unavailable
// property is normal when nothing is loaded.
func (p *Player) readList(name string, v any) bool {
	err := p.h.JSON(name, v)
	if err != nil && !errors.Is(err, mpv.ErrUnavailable) {
		p.report("read "+name, err)
	}
	return err == nil
}
