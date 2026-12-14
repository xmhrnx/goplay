package app

import (
	"context"
	"time"

	"github.com/mehran9675/goplay/internal/cast"
)

// startCastScan looks for devices for a while; results arrive through
// Post.
func (a *App) startCastScan() {
	c := &a.cast
	c.scanMu.Lock()
	if c.scanCancel != nil {
		c.scanCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	c.scanCancel = cancel
	c.scanMu.Unlock()
	c.scanning = true
	for _, d := range c.devices {
		if err := d.Close(); err != nil {
			a.appendLog("warn", "cast", d.Name()+": "+err.Error())
		}
	}
	c.devices = nil
	go func() {
		cast.Discover(ctx, func(d cast.Device) {
			a.Post(func() {
				c.devices = append(c.devices, d)
				cast.SortDevices(c.devices)
			})
		})
		a.Post(func() { c.scanning = false })
	}()
}

func (a *App) stopCastScan() {
	c := &a.cast
	c.scanMu.Lock()
	if c.scanCancel != nil {
		c.scanCancel()
		c.scanCancel = nil
	}
	c.scanMu.Unlock()
	c.scanning = false
}
