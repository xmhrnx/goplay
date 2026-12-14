package app

import (
	"strconv"

	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func (c *prefControl) helpText() string {
	d := c.def
	help := ""
	if d.Help != "" {
		help = tr(d.Help)
	}
	if d.Restart {
		if help != "" {
			help += " "
		}
		help += tr("Takes effect when GoPlay restarts.")
	}
	return help
}

func (c *prefControl) rangeLabel(v string) string {
	f, _ := strconv.ParseFloat(v, 64)
	return formatRange(c.def, f) + c.def.Unit
}

func (c *prefControl) rowStyle() styles.Styles {
	if c.txt != nil && c.def.Lines > 1 {
		return styles.Styles{Width: -1, FlexDirection: properties.FlexDirectionColumn, Gap: 8, Padding: properties.SymmetricInset(0, 10)}
	}
	return styles.Styles{Width: -1, FlexDirection: properties.FlexDirectionRow, Gap: 16, Align: properties.AlignCenter, Wrap: properties.WrapNoWrap, Padding: properties.SymmetricInset(0, 10)}
}
