package typography

import (
	"os"
	"runtime"

	"gioui.org/font"
	"gioui.org/font/opentype"
)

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
	case "windows":
		dir := os.Getenv("WINDIR") + `\Fonts\`
		add(dir+"segoeui.ttf", font.Normal)
		add(dir+"seguisb.ttf", font.SemiBold)
		add(dir+"segoeuib.ttf", font.Bold)
	case "darwin":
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
