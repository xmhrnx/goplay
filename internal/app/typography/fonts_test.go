package typography

import (
	"slices"
	"testing"

	"gioui.org/font"
	"github.com/xmhrnx/giode/v2/ui/fonts"
)

func TestFallbackLoading(t *testing.T) {
	f := New("en-US")
	f.ForText("Café — Ελληνικά · Привет", "−00:20")
	if f.loaded {
		t.Fatal("basic text caused eager fallback parsing")
	}
	f.ForText("映画.mkv")
	if len(f.scripts) == 0 {
		t.Fatal("Japanese filename did not load fallback fonts")
	}
	first := &f.scripts[0]
	f.SetLocale("ur_PK")
	if &f.scripts[0] != first {
		t.Fatal("parsed scripts again on locale change")
	}
	index := func(name string) int {
		return slices.IndexFunc(fonts.Collection(), func(face font.FontFace) bool { return string(face.Font.Typeface) == name })
	}
	arabic := "NotoSansArabic-Regular"
	if index(nastaliq) < 0 || index(nastaliq) >= index(arabic) {
		t.Fatal("Urdu must prefer Nastaliq")
	}
	f.SetLocale("ar")
	if index(arabic) < 0 || index(arabic) >= index(nastaliq) {
		t.Fatal("Arabic must prefer Noto Sans Arabic")
	}
}
