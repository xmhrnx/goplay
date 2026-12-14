package app

import (
	"github.com/mehran9675/goplay/internal/cast"
)

func (a *App) castStateLabel() string {
	c := &a.cast
	state := map[cast.State]string{
		cast.StateLoading: tr("Loading on"), cast.StatePlaying: tr("Playing on"), cast.StatePaused: tr("Paused on"),
		cast.StateBuffering: tr("Buffering on"), cast.StateIdle: tr("Connected to"), cast.StateStopped: tr("Finished on"),
	}[c.status.State]
	if state == "" {
		state = tr("Casting to")
	}
	return state
}
