package themes

import "image/color"

type Theme struct {
	Bg color.Color
	Fg color.Color

	SelectionHeadFg color.Color
	SelectionHeadBg color.Color
	SelectionTailFg color.Color
	SelectionTailBg color.Color

	HeaderlineBg       color.Color
	HeaderlineFg       color.Color
	HeaderlineWinNumBg color.Color
	HeaderlineWinNumFg color.Color

	GutterBg color.Color
}
