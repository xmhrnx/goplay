package app

import (
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"

	"github.com/mehran9675/goplay/internal/app/theme"
)

// scrollBar is the scroll bars' look: a thin thumb, no track, set in
// from the edge, shown while scrolling or pointed at.
func scrollBar() properties.ScrollBar {
	return properties.ScrollBar{
		Width: 5, MinThumbLength: 32, Inset: 4, AutoHide: true,
		ThumbColor: "#ffffff40", TrackColor: "transparent",
	}
}

// listStyles are a list's styles with GoPlay's scroll bar.
func listStyles() styles.Styles {
	return styles.Styles{BorderColor: theme.Border, ScrollBar: scrollBar()}
}

// setupTheme installs the palette Giode components draw with.
func setupTheme() {
	properties.SetMode(properties.ModeDark)
	properties.SetPalette(properties.ModeDark, properties.Palette{
		Primary:    theme.Highlight,
		Secondary:  theme.Muted,
		Background: theme.Background,
		Surface:    theme.Surface,
		Text:       theme.Text,
		Border:     theme.Border,
		OnPrimary:  theme.OnLight,
		Muted:      theme.Muted,
		Accent:     theme.Highlight,
		Success:    "#3ecf8e",
		Warning:    "#f5a524",
		Danger:     theme.Danger,
		Info:       "#c9c9d1",
	})
	registerIcons()
}

// scrollStyles fill a scrolling page and use goplay's scroll bar.
func scrollStyles() styles.Styles {
	return styles.Styles{Width: -1, Height: -1, ScrollBar: scrollBar()}
}
