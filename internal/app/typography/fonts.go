// Package typography manages the player’s interface and fallback fonts.
package typography

import (
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
	"github.com/xmhrnx/giode/v2/ui/fonts"

	notofonts "github.com/mehran9675/goplay/fonts"
)

// uiFamily names the platform's interface font among the registered
// fonts. Giode draws text in a list of families - the default, then
// every other registered family - so the interface font needs a name
// of its own to come first: a face without one is left out of the
// list, and text would fall to the first named face instead.
const uiFamily = "GoPlay UI"

// nastaliq is the Urdu font, which also covers Arabic and Persian in a
// style theirs isn't: it goes after Noto Sans Arabic unless the
// interface is in Urdu.
const nastaliq = "NotoNastaliqUrdu-Regular"

// Collection is owned by the UI thread. Most sessions only need the
// platform and Go fonts. Parsing every Noto face retains tens of MiB.
type Collection struct {
	ui, scripts []font.FontFace
	lang        string
	loaded      bool
}

// New installs the fonts needed for the initial locale.
func New(locale string) *Collection {
	f := &Collection{ui: platformFonts()}
	f.SetLocale(locale)
	return f
}

// SetLocale also changes the Arabic/Urdu fallback order.
func (f *Collection) SetLocale(locale string) {
	lang, _, _ := strings.Cut(strings.ReplaceAll(locale, "_", "-"), "-")
	f.lang = strings.ToLower(lang)
	switch f.lang {
	case "ar", "bn", "fa", "gu", "he", "hi", "hy", "ja", "ka", "kn", "ko", "ml", "mr", "pa", "ta", "te", "th", "ur", "zh":
		if !f.loaded {
			f.LoadScripts()
			return
		}
	}
	f.register()
}

// ForText handles titles and paths independently of the UI language.
func (f *Collection) ForText(values ...string) {
	if f.loaded {
		return
	}
	for _, s := range values {
		for _, r := range s {
			// The Go fonts cover Latin, Greek and Cyrillic. Ignore punctuation,
			// currency and symbols such as the playback controls' minus sign.
			if r >= 0x0530 && r < 0x1e00 || r >= 0x2e80 && r <= 0xffef {
				f.LoadScripts()
				return
			}
		}
	}
}

// LoadScripts prepares views that can contain arbitrary user input or
// every language name. Keep the parsed faces across language changes.
func (f *Collection) LoadScripts() {
	if f.loaded {
		return
	}
	f.scripts = scriptFonts()
	f.loaded = true
	f.register()
}

func (f *Collection) register() {
	scripts := slices.Clone(f.scripts)
	if f.lang != "ur" {
		slices.SortStableFunc(scripts, func(a, b font.FontFace) int {
			return boolInt(a.Font.Typeface == nastaliq) - boolInt(b.Font.Typeface == nastaliq)
		})
	}
	fallback := gofont.Regular()
	if len(f.ui) == 0 {
		fallback = gofont.Collection()
	}
	faces := slices.Concat(f.ui, fallback, scripts)
	fonts.SetDefaultFont(uiFamily)
	fonts.Register(faces)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// scriptFonts loads the embedded Noto fonts, which text falls back to
// for scripts the UI font lacks (Bengali, Thai, CJK, ...).
func scriptFonts() []font.FontFace {
	files, err := notofonts.FS.ReadDir(".")
	if err != nil {
		return nil
	}
	var faces []font.FontFace
	for _, file := range files {
		data, err := notofonts.FS.ReadFile(file.Name())
		if err != nil {
			continue
		}
		fs, err := opentype.ParseCollection(data)
		if err != nil {
			continue
		}
		for _, f := range fs {
			// Each needs a family of its own: Gio keys faces by their
			// description, so one sharing the UI font's would replace it.
			f.Font.Typeface = font.Typeface(strings.TrimSuffix(file.Name(), ".ttf"))
			faces = append(faces, f)
		}
	}
	return faces
}
