package app

import (
	"context"
	"sync"

	"github.com/mehran9675/goplay/internal/cast"
	"github.com/mehran9675/goplay/internal/library"
)

// castState is device discovery and the active cast.
type castState struct {
	scanMu     sync.Mutex
	scanCancel context.CancelFunc
	scanning   bool
	devices    []cast.Device

	session    *cast.Session
	device     string // name of the device being cast to
	connecting string // name of the device being connected to
	status     cast.Status
	path       string // what's being cast
}

func (a *App) casting() bool { return a.cast.session != nil }

// castTo starts playing the current file on d, from where it is now.
func (a *App) castTo(d cast.Device) {
	st := &a.player.State
	if st.Idle {
		a.toast(tr("Open a video first, then cast it"))
		return
	}
	if library.IsDiscURL(st.Path) {
		a.toast(tr("DVDs and Blu-rays can't be cast"))
		return
	}
	a.stopCastScan()
	if a.casting() {
		a.stopCasting()
	}
	item := a.castItem()
	a.cast.connecting = d.Name()
	a.player.SetPause(true)
	go func() {
		s, err := cast.Start(context.Background(), d, item, func(status cast.Status) {
			a.Post(func() { a.castStatus(status) })
		})
		a.Post(func() {
			a.cast.connecting = ""
			if err != nil {
				a.toastError(tr("Couldn't cast to {device}: {error}", "device", d.Name(), "error", err))
				return
			}
			a.cast.session = s
			a.cast.device = d.Name()
			a.cast.path = item.Path
			a.cast.status = cast.Status{State: cast.StateLoading, Position: item.Start, Duration: item.Duration, Volume: -1}
			msg := tr("Casting to {device}", "device", d.Name())
			if s.Converted() {
				msg += " (converting with FFmpeg)"
			}
			a.toast(msg)
			a.afterPlayerChange()
		})
	}()
}

// castCurrent sends a newly opened file to the device being cast to.
func (a *App) castCurrent() {
	if !a.casting() || a.player.State.Path == a.cast.path {
		return
	}
	d := a.cast.session.Device
	// The device is about to load the new file, so a failure to stop
	// the old one only matters to the log.
	if err := a.cast.session.Stop(); err != nil {
		a.appendLog("warn", "cast", d.Name()+": "+err.Error())
	}
	a.cast.session = nil
	a.castTo(d)
}

func (a *App) castStatus(s cast.Status) {
	if !a.casting() {
		return
	}
	if s.Volume < 0 {
		s.Volume = a.cast.status.Volume
	}
	a.cast.status = s
	if s.State == cast.StateStopped && s.Duration > 0 && s.Position >= s.Duration-2 {
		// Finished on the TV: move on like local playback would.
		if len(a.player.State.Playlist) > a.player.State.PlaylistPos+1 {
			a.player.PlaylistNext()
			a.Post(a.castCurrent)
		}
	}
}

// stopCasting ends the cast and continues here from where the device
// got to.
func (a *App) stopCasting() {
	if !a.casting() {
		return
	}
	s := a.cast.session
	pos := a.cast.status.Position
	a.cast.session = nil
	name := a.cast.device
	a.castCommand(s.Stop)
	if a.player.State.Path == a.cast.path && pos > 0 {
		a.player.Seek(pos, false)
	}
	a.toast(tr("Stopped casting to {device}", "device", name))
	a.afterPlayerChange()
}
