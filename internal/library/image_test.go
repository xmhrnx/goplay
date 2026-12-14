package library

import (
	"os"
	"path/filepath"
	"testing"
)

func TestImageKind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.iso")
	for _, tc := range []struct {
		name   string
		offset int
		marker string
		size   int64
		want   DiscKind
	}{
		{"split DVD marker", (64 << 10) - 2, "VIDEO_TS", 9_000_000_000, DVD},
		{"split Blu-ray marker", (64 << 10) - 2, "BDMV", 1_000_000, BluRay},
		{"size fallback", 0, "", 9_000_000_000, BluRay},
	} {
		writeFile(t, path, append(make([]byte, tc.offset), tc.marker...))
		if got := imageKind(path, tc.size); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}

	// A Blu-ray marker takes precedence even when it appears later.
	data := make([]byte, 128<<10)
	copy(data, "VIDEO_TS")
	writeFile(t, path, append(data, "BDMV"...))
	if got := imageKind(path, 1_000_000); got != BluRay {
		t.Errorf("both markers: got %v, want BluRay", got)
	}
}

func BenchmarkImageKind(b *testing.B) {
	const size = 32 << 20
	path := filepath.Join(b.TempDir(), "movie.iso")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		b.Fatal(err)
	}
	if err := os.Truncate(path, size); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(size)
	b.ReportAllocs()
	for b.Loop() {
		if imageKind(path, size) != DVD {
			b.Fatal("expected DVD")
		}
	}
}
