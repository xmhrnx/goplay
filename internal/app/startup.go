package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mehran9675/goplay/internal/library"
	"github.com/mehran9675/goplay/internal/player"
	"github.com/mehran9675/goplay/internal/settings"
)

func (a *App) loadPrefs() {
	path, histPath := "", ""
	if a.configDir != "" {
		path = filepath.Join(a.configDir, "settings.json")
		histPath = filepath.Join(a.configDir, "recent.json")
	}
	s, err := settings.Load(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "GoPlay: settings:", err)
	}
	a.settings = s
	h, err := library.LoadHistory(histPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "GoPlay: recent files:", err)
	}
	a.history = h
}

// startPlayer creates mpv with the user's settings. Its render context
// is made on the render thread, on the first frame (drawVideo).
func (a *App) startPlayer() error {
	var opts []player.Option
	for _, o := range a.settings.MPVOptions() {
		opts = append(opts, player.Option{Name: o.Name, Value: o.Value})
	}
	opts = append(opts, player.Option{Name: "alang", Value: a.audioLanguages()})
	if a.settings.Bool(settings.KeyRememberVolume) && a.settings.Get(settings.KeyVolume) != "" {
		opts = append(opts, player.Option{Name: "volume", Value: a.settings.Get(settings.KeyVolume)})
	}
	p, err := player.New(player.Config{
		Options:    opts,
		ConfigDir:  a.configDir,
		LoadConfig: a.settings.Bool(settings.KeyMPVConf),
		LogLevel:   a.settings.Get(settings.KeyLogLevel),
		Wakeup: func() {
			if !a.mpvPending.Swap(true) {
				a.g.Post(a.processPlayer)
			}
		},
	})
	var optErr *player.OptionError
	switch {
	case p == nil:
		return fmt.Errorf("mpv: %w", err)
	case err != nil && errors.As(err, &optErr):
		a.starting = append(a.starting, func() { a.toastError(optErr.Error()) })
	}
	a.player = p
	p.OnLog = a.appendLog
	p.OnFileLoaded = a.fileLoaded
	p.OnStartFile = a.startFile
	p.OnEndFile = a.fileEnded
	return nil
}
