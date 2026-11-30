package themes

import "charm.land/lipgloss/v2"

// a minimal dark theme that blends some colors from bloodborne and tokyo night.
// https://www.beesmygod.com/significant-colors-in-bloodborne/

func Bloodborne() *Theme {
	return &Theme{
		Bg: lipgloss.Color("#24283b"),
		Fg: lipgloss.Color("#c0caf5"),

		SelectionHeadFg: lipgloss.Color("#ff0000"),
		SelectionHeadBg: lipgloss.Color("#00ff00"),
		SelectionTailFg: lipgloss.Color("#ffaaaa"),
		SelectionTailBg: lipgloss.Color("#aaaaff"),

		HeaderlineBg:       lipgloss.Color("#1f2335"),
		HeaderlineFg:       lipgloss.Color("#c0caf5"),
		HeaderlineWinNumBg: lipgloss.Color("#181b29"),
		HeaderlineWinNumFg: lipgloss.Color("#c0caf5"),

		GutterBg: lipgloss.Color("#24283b"),
	}
}
