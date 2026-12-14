package app

import (
	"github.com/mehran9675/goplay/internal/cast"
)

func deviceDetails(dev cast.Device) (string, string) {
	icon := "tv"
	if dev.Kind() == "Chromecast" {
		icon = "cast"
	}
	sub := dev.Kind()
	if dev.Model() != "" {
		sub += " · " + dev.Model()
	}
	return icon, sub
}
