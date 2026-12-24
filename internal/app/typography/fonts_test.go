package typography

import (
	"slices"
	"testing"

	"github.com/xmhrnx/giode/v2/ui/fonts"

	"github.com/mehran9675/goplay/internal/settings"
)

// fallbacks are the embedded fonts registered, in fallback order.
func fallbacks(f *Collection) []string {
	var names []string
	for _, face := range fonts.Collection() {
		if name := string(face.Font.Typeface); slices.Contains(f.files, name) {
			names = append(names, name)
		}
	}
	return names
}

func TestFallbackLoading(t *testing.T) {
	f := New("en-US")
	for _, tt := range []struct {
		text string
		want []string
	}{
		{"Café — Ελληνικά · Привет −00:20", nil},
		{"שלום.mkv", []string{"NotoSansHebrew-Regular"}},
		{"영화.mkv", []string{"NotoSansHebrew-Regular", "NotoSansKR-Regular"}},
		{"映画.mkv", []string{"NotoSansHebrew-Regular", "NotoSansJP-Regular", "NotoSansKR-Regular", "NotoSansSC-Regular", "NotoSansTC-Regular"}},
	} {
		f.ForText(tt.text)
		if got := fallbacks(f); !slices.Equal(got, tt.want) {
			t.Errorf("after %q: fallback fonts %v, want %v", tt.text, got, tt.want)
		}
	}
}

// TestLanguageNames checks the list of languages in Settings needs no
// other font: scripts/language-fonts.py makes them from it.
func TestLanguageNames(t *testing.T) {
	covered := func(r rune) bool {
		for _, face := range languageNames() {
			if _, ok := face.Face.Face().NominalGlyph(r); ok {
				return true
			}
		}
		return false
	}
	for _, o := range settings.Lookup(settings.KeyLanguage).Options {
		for _, r := range o.Label {
			if filesFor(r) != nil && !covered(r) {
				t.Errorf("%s: no font in fonts/names has %q", o.Label, r)
			}
		}
	}
}

func TestArabicOrder(t *testing.T) {
	const arabic = "NotoSansArabic-Regular"
	f := New("ar")
	if got := fallbacks(f); !slices.Equal(got, []string{arabic, nastaliq}) {
		t.Errorf("Arabic: %v, want Noto Sans Arabic first", got)
	}
	f.SetLocale("ur_PK")
	if got := fallbacks(f); !slices.Equal(got, []string{nastaliq, arabic}) {
		t.Errorf("Urdu: %v, want Nastaliq first", got)
	}
}

// TestScriptFonts checks the fonts named for each script are embedded.
func TestScriptFonts(t *testing.T) {
	files := allFiles()
	for _, s := range scripts {
		for _, name := range s.files {
			if !slices.Contains(files, name) {
				t.Errorf("%s isn't embedded", name)
			}
		}
	}
}

func TestFilesFor(t *testing.T) {
	for r, want := range map[rune][]string{
		'a': nil,
		'−': nil,
		'【': {"NotoSansJP-Regular"},
		'！': {"NotoSansJP-Regular"},
		'ก': {"NotoSansThai-Regular"},
		'฿': allFiles(), // no script's own, and only the Thai font has it
	} {
		if got := filesFor(r); !slices.Equal(got, want) {
			t.Errorf("filesFor(%q) = %v, want %v", r, got, want)
		}
	}
}
