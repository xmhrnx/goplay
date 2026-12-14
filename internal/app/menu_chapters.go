package app

import (
	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"github.com/mehran9675/goplay/internal/player"
)

func (u *ui) chaptersItems(m *menu.Menu) {
	a := u.a
	st := &a.player.State

	for i, c := range st.Chapters {
		title := chapterTitle(c.Title, i)
		a.fonts.ForText(title)
		radio(m, player.FormatTime(c.Time)+"   "+ellipsize(title, 40), func() bool { return i == st.Chapter }, func() { a.player.SetChapter(i) })
	}
}

func chapterTitle(title string, i int) string {
	if title == "" {
		return tr("Chapter {number}", "number", i+1)
	}
	return title
}
