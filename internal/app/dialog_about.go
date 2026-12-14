package app

// aboutDialog shows GoPlay's version and what it's built with.
type aboutDialog struct {
	modal
}

func (d *aboutDialog) show() { d.open = true }
