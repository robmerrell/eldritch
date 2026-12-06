package themes

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// a minimal dark theme that blends some colors from bloodborne and tokyo night.
// https://www.beesmygod.com/significant-colors-in-bloodborne/

func Bloodborne() *Theme {
	return &Theme{
		Bg: lipgloss.Color("#24283b"),
		Fg: lipgloss.Color("#c0caf5"),

		HeaderlineBg:       lipgloss.Color("#1f2335"),
		HeaderlineFg:       lipgloss.Color("#c0caf5"),
		HeaderlineWinNumBg: lipgloss.Color("#181b29"),
		HeaderlineWinNumFg: lipgloss.Color("#c0caf5"),

		GutterBg: lipgloss.Color("#24283b"),

		captures: map[string]color.Color{
			"keyword.control.import": lipgloss.Color("#a12233"),
		},
	}
}
