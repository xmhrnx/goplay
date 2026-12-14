package app

import (
	"math"
	"strconv"
	"strings"
)

func parseTimeInput(s string, duration float64) (float64, bool) {
	s = strings.TrimSpace(s)
	if before, ok := strings.CutSuffix(s, "%"); ok {
		f, err := strconv.ParseFloat(before, 64)
		if err != nil || !(f >= 0 && f <= 100) || !(duration > 0) || math.IsInf(duration, 1) {
			return 0, false
		}
		return duration * (f / 100), true
	}
	var total float64
	for part := range strings.SplitSeq(s, ":") {
		f, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || f < 0 {
			return 0, false
		}
		total = total*60 + f
	}
	return total, s != "" && !math.IsNaN(total) && !math.IsInf(total, 0)
}
