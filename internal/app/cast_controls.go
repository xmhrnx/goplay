package app

import "github.com/mehran9675/goplay/internal/cast"

func (a *App) castTogglePause() {
	s := a.cast.session
	if a.cast.status.State == cast.StatePlaying || a.cast.status.State == cast.StateBuffering {
		a.cast.status.State = cast.StatePaused
		a.castCommand(s.Pause)
	} else {
		a.cast.status.State = cast.StatePlaying
		a.castCommand(s.Play)
	}
}

func (a *App) castSeek(t float64) {
	t = max(0, t)
	if d := a.cast.status.Duration; d > 0 {
		t = min(t, d)
	}
	a.cast.status.Position = t
	s := a.cast.session
	a.castCommand(func() error { return s.Seek(t) })
}

func (a *App) castVolume(v float64) {
	a.cast.status.Volume = v
	s := a.cast.session
	a.castCommand(func() error { return s.SetVolume(v) })
}

// castCommand sends a command to the cast device off the UI goroutine,
// since it waits on the network, and tells the user if the device
// didn't take it.
func (a *App) castCommand(send func() error) {
	name := a.cast.device
	go func() {
		if err := send(); err != nil {
			a.Post(func() { a.toastError(tr("Couldn't control {device}: {error}", "device", name, "error", err)) })
		}
	}()
}
