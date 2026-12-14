package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/button"
)

// welcomeScreen is the empty state: what to open, and what was played
// lately. Once everything has played it's the finished screen, over the
// last frame.
type welcomeScreen struct {
	u                                  *ui
	openBtn, urlBtn, folderBtn, netBtn *button.Button
	// againBtn and openNextBtn are the finished screen's: there the
	// replay is the main action and opening another file comes second.
	againBtn, openNextBtn *button.Button
}
