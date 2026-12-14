package theme

// Pick chooses a value for the active or inactive state.
func Pick(active bool, on, off string) string {
	if active {
		return on
	}
	return off
}

func Row(current, hovered bool) string {
	if current {
		return Surface3
	}
	return Pick(hovered, Surface2, "")
}
