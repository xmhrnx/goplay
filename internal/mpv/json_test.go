package mpv

import (
	"testing"
)

// BenchmarkPlaylistJSON measures the cost of refreshing a long playlist.
func BenchmarkPlaylistJSON(b *testing.B) {
	m, err := Create()
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(m.Destroy)
	if err := m.SetOption("config", "no"); err != nil {
		b.Fatal(err)
	}
	if err := m.Initialize(); err != nil {
		b.Fatal(err)
	}
	for range 500 {
		if err := m.Command("loadfile", "https://example.invalid/media/episode-1234567.mkv", "append"); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		var list []struct{ Filename string }
		if err := m.JSON("playlist", &list); err != nil {
			b.Fatal(err)
		}
		if len(list) != 500 {
			b.Fatalf("got %d playlist entries, want 500", len(list))
		}
	}
}
