package app

import (
	"os"
	"runtime"
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
	"github.com/xmhrnx/giode/ui/fonts"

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

// uiFonts are the fonts text is drawn with, parsed once: the platform's
// interface font, and the Noto fonts for the scripts it lacks.
type uiFonts struct {
	ui, scripts []font.FontFace
}

func loadUIFonts() *uiFonts {
	return &uiFonts{ui: platformFonts(), scripts: scriptFonts()}
}

// register makes the fonts the ones text uses for locale: the
// interface font, the Go fonts for the Latin, Greek and Cyrillic it
// lacks (or all of it where it's missing), then the script fonts.
func (f *uiFonts) register(locale string) {
	scripts := slices.Clone(f.scripts)
	if lang, _, _ := strings.Cut(strings.ReplaceAll(locale, "_", "-"), "-"); lang != "ur" {
		slices.SortStableFunc(scripts, func(a, b font.FontFace) int {
			return boolInt(a.Font.Typeface == nastaliq) - boolInt(b.Font.Typeface == nastaliq)
		})
	}
	faces := slices.Concat(f.ui, gofont.Collection(), scripts)
	fonts.SetDefaultFont(uiFamily)
	fonts.Register(faces)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// platformFonts loads the platform's interface font - Segoe UI on
// Windows, Helvetica Neue on macOS, Cantarell or DejaVu Sans on Linux -
// as uiFamily.
func platformFonts() []font.FontFace {
	var candidates []struct {
		path   string
		weight font.Weight
	}
	add := func(path string, w font.Weight) {
		candidates = append(candidates, struct {
			path   string
			weight font.Weight
		}{path, w})
	}
	switch runtime.GOOS {
	case goosWindows:
		dir := os.Getenv("WINDIR") + `\Fonts\`
		add(dir+"segoeui.ttf", font.Normal)
		add(dir+"seguisb.ttf", font.SemiBold)
		add(dir+"segoeuib.ttf", font.Bold)
	case goosDarwin:
		add("/System/Library/Fonts/HelveticaNeue.ttc", font.Normal)
	default:
		add("/usr/share/fonts/cantarell/Cantarell-VF.otf", font.Normal)
		add("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", font.Normal)
		add("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", font.Bold)
		add("/usr/share/fonts/TTF/DejaVuSans.ttf", font.Normal)
	}
	var faces []font.FontFace
	for _, c := range candidates {
		data, err := os.ReadFile(c.path)
		if err != nil {
			continue
		}
		fs, err := opentype.ParseCollection(data)
		if err != nil {
			continue
		}
		for _, f := range fs {
			// A collection (.ttc) carries its own weights; a single
			// file is the weight it was listed as.
			if len(fs) == 1 {
				f.Font.Weight = c.weight
			}
			f.Font.Typeface = uiFamily
			faces = append(faces, f)
		}
	}
	return faces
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
