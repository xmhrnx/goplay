package app

import (
	"github.com/mehran9675/goplay/internal/library"
)

func (u *ui) editionLabel() string {
	if library.IsDiscURL(u.a.player.State.Path) {
		return tr("Titles")
	}
	return tr("Editions")
}
