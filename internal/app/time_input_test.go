package app

import "testing"

func TestParseTimeInput(t *testing.T) {
	for input, want := range map[string]float64{"1:23:45": 5025, " 50% ": 60, "0": 0, "3.5": 3.5} {
		if got, ok := parseTimeInput(input, 120); !ok || got != want {
			t.Errorf("%q got %v, %v, want %v", input, got, ok, want)
		}
	}
	for _, input := range []string{"", "NaN", "NaN%", "+Inf", "-1%", "101%", "1e308:00", "1::2"} {
		if _, ok := parseTimeInput(input, 120); ok {
			t.Errorf("accepted invalid time %q", input)
		}
	}
}
