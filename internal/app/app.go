// Package app is goplay itself: it wires the player (mpv), the window
// and the Giode UI together, and holds the views.
//
// Files: app.go (the window), commands.go (every command),
// media.go (opening files and URLs), stereo.go (3D and 360°), casting.go
// (Chromecast and DLNA), theme.go and icons.go (look), and .gox views.
//
// The window is a giode.App: mpv draws each video frame in its
// underlay, straight into the window's OpenGL framebuffer, and the UI is
// drawn over it.
//
// Threading: everything here runs on the UI goroutine, except the
// underlay (drawVideo), which runs on the window's render thread and
// only touches the render context. mpv's threads and background
// goroutines hand work to the UI goroutine with Post.
package app

import (
	"github.com/mehran9675/goplay/internal/selfupdate"
	"image"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"github.com/mehran9675/goplay/internal/actions"
	"github.com/mehran9675/goplay/internal/app/theme"
	"github.com/mehran9675/goplay/internal/app/typography"
	"github.com/mehran9675/goplay/internal/hdr"
	"github.com/mehran9675/goplay/internal/library"
	"github.com/mehran9675/goplay/internal/mpv"
	"github.com/mehran9675/goplay/internal/player"
	"github.com/mehran9675/goplay/internal/settings"
)

// App is the running player.
type App struct {
	g        *giode.App
	player   *player.Player
	settings *settings.Store
	fonts    *typography.Collection
	history  *library.History
	actions  *actions.Registry
	ui       *ui

	configDir string

	// The render context lives on the render thread (see drawVideo).
	rend       *mpv.RenderContext
	rendFailed bool
	// converter and drawn are the render thread's too (hdr_output.go).
	converter *hdr.Converter
	drawn     surface
	// showVideo tells the render thread whether to draw mpv's picture:
	// not while idle or casting, when the UI paints its own background.
	showVideo atomic.Bool

	hdr hdrOutput
	// hdrReady is set while mpv's output is for an HDR surface; switching
	// counts down the frames a new surface has to appear in.
	hdrReady  atomic.Bool
	switching atomic.Int32

	// mpvPending is set while a Post to process mpv's events is queued.
	mpvPending atomic.Bool

	// dirty asks for another frame once this one is done.
	dirty bool

	// The window: its title as last set and its size in pixels.
	title string
	// screenOn is whether the display is being kept awake.
	screenOn bool
	winSize  image.Point

	// starting runs once the video output is ready (or failed): the files
	// and commands from the command line. mpv turns video off for a file
	// that starts before it.
	starting []func()
	ready    bool

	// pausedHidden is set when minimizing paused playback, to resume it
	// on the way back.
	pausedHidden bool

	logMu sync.Mutex
	log   []string // mpv log lines, newest last

	stereo stereoState
	cast   castState

	// audioChoice is the audio track the viewer last picked, played in
	// the files after it until GoPlay closes (see pickTrack).
	audioChoice atomic.Pointer[player.TrackChoice]

	// lastPath and lastPos remember the file being played, for the
	// recent list when it ends.
	lastPath  string
	lastTitle string
	// resumeSaved is set once Quit has saved where playback was, so
	// shutdown doesn't save it again, paused.
	resumeSaved bool

	// startupCommands run once the first file has loaded (--run).
	startupCommands []string
}

// Version is goplay's version, set at build time with -ldflags.
var Version = "dev"

// New sets up the player and window. files are opened, then commands
// (action IDs) run, once the window shows. icon is the window icon, as
// PNG.
func New(files, commands []string, icon []byte) (*App, error) {
	// Most of a video player's memory is mpv's; keep the Go side lean.
	debug.SetGCPercent(50)

	a := &App{actions: actions.NewRegistry()}
	dir, err := settings.ConfigDir()
	if err == nil {
		a.configDir = dir
	}
	a.loadPrefs()

	a.g = giode.New(giode.Config{
		Title:     "GoPlay",
		Locale:    uiLocale(a.settings.Get(settings.KeyLanguage)),
		Intl:      intlOptions,
		Size:      image.Pt(960, 600),
		MinSize:   image.Pt(360, 240),
		Resizable: true,
		Center:    true,
		NativeFrame: giode.NativeFrame{
			Appearance: giode.FrameAppearanceDark,
			TitleBar:   theme.Surface,
			TitleText:  theme.Text,
			Border:     theme.Border,
			Corners:    giode.FrameCornersRound,
		},
		Background: theme.Background,
		Icon:       icon,
		Renderer:   giode.RendererOpenGL,
		Underlay:   a.drawVideo,
		// mpv's render context must be freed while the GL context is
		// current.
		UnderlayRelease: a.releaseVideo,
		OnEvent:         a.windowEvent,
		OnKey:           a.onKey,
		OnFileDrop:      a.dropped,
		OnOpenURL:       a.openedURL,
		OnContextAction: func(_ string, paths []string) {
			a.whenReady(func() { a.openItems(paths, false) })
		},
		OnStartup: func() {
			if runtime.GOOS == "linux" {
				// Linux file managers find "Play with GoPlay" in the
				// user's home; the other systems' installers add it.
				if err := a.g.InstallContextActions(); err != nil {
					a.appendLog("error", "goplay", "adding Play with GoPlay to the file manager: "+err.Error())
				}
			}
		},
		OnReady:             a.keepSystemTitleBar,
		OnWindowStateChange: a.windowStateChanged,
		OnShutdown:          a.shutdown,
	})

	if err := a.startPlayer(); err != nil {
		return nil, err
	}

	setupTheme()
	a.fonts = typography.New(uiLocale(a.settings.Get(settings.KeyLanguage)))
	a.registerCommands()
	a.applyKeyBindings()
	a.ui = newUI(a)

	if len(files) > 0 {
		a.starting = append(a.starting, func() { a.openItems(files, false) })
	}
	switch {
	case len(commands) > 0 && len(files) > 0:
		// Commands that act on the file wait for it to load.
		a.startupCommands = commands
	case len(commands) > 0:
		a.starting = append(a.starting, func() { a.runCommands(commands) })
	}
	return a, nil
}

// Run shows the window and runs until it closes; the process ends
// with it.
func (a *App) Run() error {
	return selfupdate.Updates.Run(a.g, func() giode.Element { return elements.Raw(a.frame) })
}
