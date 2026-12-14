package app

import (
	"math"
	"strconv"

	"github.com/mehran9675/goplay/internal/settings"
)

// rangeValue maps slider position v to d's range, snapped to its step.
func rangeValue(d *settings.Def, v float32) float64 {
	f := d.Min + math.Round(float64(v)*(d.Max-d.Min)/d.Step)*d.Step
	return math.Min(d.Max, math.Max(d.Min, f))
}

// formatRange writes a Range value with as many decimals as its step.
func formatRange(d *settings.Def, f float64) string {
	decimals := 0
	for s := d.Step; s < 0.999 && decimals < 3; s *= 10 {
		decimals++
	}
	return strconv.FormatFloat(f, 'f', decimals, 64)
}
