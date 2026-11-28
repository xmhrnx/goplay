package app

import (
	"github.com/xmhrnx/giode/components/iconbutton"
	"github.com/xmhrnx/giode/elements"
	"github.com/xmhrnx/giode/styles"
	"github.com/xmhrnx/giode/styles/properties"
)

// titleBar puts the title bar on a solid strip beside the video, or on a
// soft fade from the top edge over it.
func (u *ui) titleBar(overlay bool) elements.Element {
	st := styles.Styles{Width: -1, Height: -1, Background: colSurface}
	if overlay {
		st.Background = ""
		st.BackgroundGradient = properties.Linear(180, "#000000b3", "#00000000")
	}
	return elements.Box(st, u.title)
}

func (u *ui) windowTitle() string {
	st := &u.a.player.State
	switch {
	case u.a.casting():
		return tr("{title} — casting to {device}", "title", st.Title, "device", u.a.cast.device)
	case !st.Idle && st.Title != "":
		return st.Title
	}
	return "GoPlay"
}

// titleButtons are the title bar's extra controls: the app menu.
func (u *ui) titleButtons() []elements.Element {
	more := titleBarButton("menu", tr("Menu"), u.titleHeightDp(), func() { u.openAppMenu() })
	u.appMenuAnchor = &anchor{el: more}
	return []elements.Element{u.appMenuAnchor}
}

// titleBarButton is shaped like the window buttons beside it: 46 wide,
// filling the bar's height h (in dp) and no more, so its hover doesn't
// spill over the video below.
func titleBarButton(icon, label string, h int, onClick func()) *iconbutton.Button {
	const w, size = 46, 16
	return iconbutton.New(ic(icon, size, colText), styles.Styles{
		Color:   colText,
		Width:   w,
		Height:  properties.Height(h),
		Padding: properties.SymmetricInset((w-size)/2, (h-size)/2),
	}).Variant(iconbutton.VariantGhost).Label(label).OnClick(onClick)
}
