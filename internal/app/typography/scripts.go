package typography

import (
	"embed"
	"path"
	"strings"
	"unicode"

	"gioui.org/font"
	"gioui.org/font/opentype"

	notofonts "github.com/mehran9675/goplay/fonts"
)

// script is a set of characters and the embedded fonts that draw them.
type script struct {
	table *unicode.RangeTable
	files []string
	// langs are the interface languages written in it.
	langs []string
}

// scripts are what the fallback fonts cover, each once: a font only
// costs memory when text needs it.
var scripts = []script{
	{unicode.Arabic, []string{"NotoSansArabic-Regular", nastaliq}, []string{"ar", "fa", "ur"}},
	{unicode.Armenian, []string{"NotoSansArmenian-Regular"}, []string{"hy"}},
	{unicode.Bengali, []string{"NotoSansBengali-Regular"}, []string{"bn"}},
	{unicode.Devanagari, []string{"NotoSansDevanagari-Regular"}, []string{"hi", "mr"}},
	{unicode.Georgian, []string{"NotoSansGeorgian-Regular"}, []string{"ka"}},
	{unicode.Gujarati, []string{"NotoSansGujarati-Regular"}, []string{"gu"}},
	{unicode.Gurmukhi, []string{"NotoSansGurmukhi-Regular"}, []string{"pa"}},
	{unicode.Hebrew, []string{"NotoSansHebrew-Regular"}, []string{"he"}},
	// Each Han character is in only one of the three.
	{unicode.Han, []string{"NotoSansJP-Regular", "NotoSansSC-Regular", "NotoSansTC-Regular"}, []string{"ja", "zh"}},
	{unicode.Hiragana, []string{"NotoSansJP-Regular"}, nil},
	{unicode.Katakana, []string{"NotoSansJP-Regular"}, nil},
	{unicode.Hangul, []string{"NotoSansKR-Regular"}, []string{"ko"}},
	{unicode.Kannada, []string{"NotoSansKannada-Regular"}, []string{"kn"}},
	{unicode.Malayalam, []string{"NotoSansMalayalam-Regular"}, []string{"ml"}},
	{unicode.Tamil, []string{"NotoSansTamil-Regular"}, []string{"ta"}},
	{unicode.Telugu, []string{"NotoSansTelugu-Regular"}, []string{"te"}},
	{unicode.Thai, []string{"NotoSansThai-Regular"}, []string{"th"}},
}

// cjkFiles draw the punctuation and full-width forms Chinese, Japanese
// and Korean share, which belong to no script.
var cjkFiles = []string{"NotoSansJP-Regular"}

// filesFor are the fonts r needs beyond the interface's own.
func filesFor(r rune) []string {
	// The Go fonts cover Latin, Greek and Cyrillic. Ignore punctuation,
	// currency and symbols such as the playback controls' minus sign.
	if (r < 0x0530 || r >= 0x1e00) && (r < 0x2e80 || r > 0xffef) {
		return nil
	}
	for i := range scripts {
		if unicode.Is(scripts[i].table, r) {
			return scripts[i].files
		}
	}
	if r >= 0x2e80 {
		return cjkFiles
	}
	// Phonetic letters, or a sign several scripts share, such as Arabic
	// digits: any of the fonts may be the one that has it.
	return allFiles()
}

// allFiles are the embedded fonts' names, in fallback order.
func allFiles() []string { return fontFiles(notofonts.FS, ".") }

func fontFiles(fs embed.FS, dir string) []string {
	entries, err := fs.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".ttf"); ok {
			names = append(names, name)
		}
	}
	return names
}

// languageNames are the fonts for the languages' names, about 1% of the
// full ones' size.
func languageNames() []font.FontFace {
	const dir = "names"
	var faces []font.FontFace
	for _, name := range fontFiles(notofonts.Names, dir) {
		faces = append(faces, parseFont(notofonts.Names, path.Join(dir, name))...)
	}
	return faces
}

// parseFont parses an embedded font. It's nil, with nothing to fall
// back to, for one that can't be read.
func parseFont(fs embed.FS, name string) []font.FontFace {
	data, err := fs.ReadFile(name + ".ttf")
	if err != nil {
		return nil
	}
	faces, err := opentype.ParseCollection(data)
	if err != nil {
		return nil
	}
	for i := range faces {
		// Each needs a family of its own: Gio keys faces by their
		// description, so one sharing the UI font's would replace it.
		faces[i].Font.Typeface = font.Typeface(name)
	}
	return faces
}
