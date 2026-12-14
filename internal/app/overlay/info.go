package overlay

import (
	"github.com/xmhrnx/giode/v2/ui/elements"
)

func infoRows(info [][2]string) []elements.Element {
	rows := make([]elements.Element, len(info))
	for i, r := range info {
		rows[i] = infoRow(r)
	}
	return rows
}
