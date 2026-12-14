package main

import "github.com/xmhrnx/giode/v2/ui/elements"

func windowColor(state elements.PressState) string {
	switch {
	case state.Pressed:
		return "#205884"
	case state.Hovered || state.Focused:
		return "#455478"
	default:
		return "#252839"
	}
}
