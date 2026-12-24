package player

import "testing"

func TestHDRFormat(t *testing.T) {
	for _, tt := range []struct {
		gamma, matrix string
		peak          float64
		want          string
	}{
		{"bt.1886", "bt.709", 1, ""},
		{"", "", 0, ""},
		{"pq", "bt.2020-ncl", 1000.0 / 203, "HDR10 (PQ), 1000 nits"},
		{"pq", "bt.2020-ncl", 0, "HDR10 (PQ)"},
		{"hlg", "bt.2020-ncl", 1000.0 / 203, "HLG, 1000 nits"},
		{"pq", "dolbyvision", 4000.0 / 203, "Dolby Vision, 4000 nits"},
	} {
		if got := hdrFormat(tt.gamma, tt.matrix, tt.peak); got != tt.want {
			t.Errorf("hdrFormat(%q, %q, %v) = %q, want %q", tt.gamma, tt.matrix, tt.peak, got, tt.want)
		}
	}
}

func TestDecoderOptions(t *testing.T) {
	for cpus, want := range map[int]string{1: "", 4: "", 6: "", 7: "6", 32: "6"} {
		got := ""
		if o := decoderOptions(cpus); len(o) > 0 {
			got = o[0].Value
		}
		if got != want {
			t.Errorf("decoder threads on %d cores = %q, want %q", cpus, got, want)
		}
	}
}
