package themes

import (
	"image/color"
)

type Theme struct {
	Bg color.Color
	Fg color.Color

	WrapMarker color.Color

	HeaderlineBg       color.Color
	HeaderlineFg       color.Color
	HeaderlineWinNumBg color.Color
	HeaderlineWinNumFg color.Color

	GutterBg color.Color

	// maps tree-sitter captures to a color
	captures map[string]color.Color
}

// CaptureColor returns the color mapped to the capture. If one isn't found then the
// Foreground color is returned.
func (t *Theme) CaptureColor(capture string) color.Color {
	color, ok := t.captures[capture]
	if !ok {
		return t.Fg
	}

	return color
}
