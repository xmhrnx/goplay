package app

import (
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"

	"github.com/mehran9675/goplay/internal/app/theme"
)

// The pieces the dialogs are built from.

func dialogStyles(width int) styles.Styles {
	return styles.Styles{
		Background:   theme.Surface,
		BorderRadius: 14,
		Padding:      properties.UniformInset(22),
		Width:        properties.Width(width),
		BoxShadow:    properties.BoxShadow{Y: 18, Blur: 48, Color: "#000000e6"},
	}
}

func fieldStyles() styles.Styles {
	return styles.Styles{Background: theme.Surface2, Color: theme.Text, BorderColor: theme.Border, BorderRadius: 8, Padding: properties.SymmetricInset(12, 10)}
}
