// Package typography manages the player’s interface and fallback fonts.
package typography

import (
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/font/gofont"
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
// platform and Go fonts. Parsing every Noto face retains tens of MiB, so
// each is parsed when text first needs it.
type Collection struct {
	ui    []font.FontFace
	names []font.FontFace // see languageNames
	lang  string
	// files are the embedded fonts, in fallback order; loaded has the
	// parsed ones.
	files  []string
	loaded map[string][]font.FontFace
}

// New installs the fonts needed for the initial locale.
func New(locale string) *Collection {
	f := &Collection{
		ui:     platformFonts(),
		names:  languageNames(),
		files:  allFiles(),
		loaded: map[string][]font.FontFace{},
	}
	f.SetLocale(locale)
	return f
}

// SetLocale also changes the Arabic/Urdu fallback order.
func (f *Collection) SetLocale(locale string) {
	lang, _, _ := strings.Cut(strings.ReplaceAll(locale, "_", "-"), "-")
	f.lang = strings.ToLower(lang)
	for i := range scripts {
		if slices.Contains(scripts[i].langs, f.lang) {
			f.need(scripts[i].files)
		}
	}
	f.register()
}

// ForText handles titles and paths independently of the UI language.
func (f *Collection) ForText(values ...string) {
	changed := false
	for _, s := range values {
		for _, r := range s {
			if files := filesFor(r); files != nil && f.need(files) {
				changed = true
			}
		}
	}
	if changed {
		f.register()
	}
}

// need parses the fonts not loaded yet, and reports whether there were
// any.
func (f *Collection) need(files []string) bool {
	parsed := false
	for _, name := range files {
		if _, ok := f.loaded[name]; !ok {
			f.loaded[name] = parseFont(notofonts.FS, name)
			parsed = true
		}
	}
	return parsed
}

func (f *Collection) register() {
	var fallbacks, last []font.FontFace
	for _, name := range f.files {
		if name == nastaliq && f.lang != "ur" {
			last = f.loaded[name]
			continue
		}
		fallbacks = append(fallbacks, f.loaded[name]...)
	}
	base := gofont.Regular()
	if len(f.ui) == 0 {
		base = gofont.Collection()
	}
	fonts.SetDefaultFont(uiFamily)
	// The names go last, so a full font that's loaded draws all of a text.
	fonts.Register(slices.Concat(f.ui, base, fallbacks, last, f.names))
}
