package app

import (
	"math"

	"github.com/mehran9675/goplay/internal/settings"
)

func (a *App) screenshot(mode string) {
	if err := a.player.Screenshot(mode); err != nil {
		a.toastError(tr("Couldn't take a screenshot: {error}", "error", err))
		return
	}
	dir, _ := a.player.Get("screenshot-dir")
	a.toast(tr("Screenshot saved to {folder}", "folder", dir))
}

// Picture transforms, remembered for this file only.

func (a *App) rotate() {
	cur, _ := a.player.Handle().Int("video-rotate")
	next := int(cur+90) % 360
	a.player.SetRotation(next)
	a.osd(tr("Rotation {degrees}°", "degrees", next))
}

func (a *App) zoomBy(d float64) {
	cur, _ := a.player.Handle().Double("video-zoom")
	v := math.Max(-2, math.Min(3, cur+d))
	a.player.SetZoom(v)
	a.osd(tr("Zoom {percent}%", "percent", int(math.Round(math.Pow(2, v)*100))))
}

func (a *App) resetZoom() {
	a.player.SetZoom(0)
	a.player.SetPan(0, 0)
	a.osd(tr("Zoom 100%"))
}

func (a *App) cycleFit() {
	order := []string{"contain", "cover", "stretch"}
	names := map[string]string{"contain": tr("Fit the window"), "cover": tr("Fill the window"), "stretch": tr("Stretch")}
	cur := a.settings.Get("fit")
	next := order[0]
	for i, f := range order {
		if f == cur {
			next = order[(i+1)%len(order)]
		}
	}
	a.setSetting("fit", next)
	a.osd(names[next])
}

// toggleSetting flips a Toggle setting and applies it.
func (a *App) toggleSetting(key, label string) {
	on := !a.settings.Bool(key)
	v := "no"
	if on {
		v = "yes"
	}
	a.setSetting(key, v)
	a.osd(onOff(tr(label), on))
}

// cpuDecoding reports whether hardware decoding is off.
func (a *App) cpuDecoding() bool { return a.settings.Get(settings.KeyHwdec) == "no" }

// toggleCPUDecode switches between decoding on the CPU and the hardware
// decoding mode chosen before.
func (a *App) toggleCPUDecode() {
	on := !a.cpuDecoding()
	mode := "no"
	if on {
		a.settings.Set(settings.KeyHwdecHardware, a.settings.Get(settings.KeyHwdec))
	} else if mode = a.settings.Get(settings.KeyHwdecHardware); mode == "" || mode == "no" {
		mode = settings.Lookup(settings.KeyHwdec).Default
	}
	a.setSetting(settings.KeyHwdec, mode)
	a.osd(onOff(tr("CPU decoding"), on))
}
