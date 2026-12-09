package themes

import (
	"charm.land/lipgloss/v2"
)

// a minimal dark theme that blends some colors from bloodborne and tokyo night.
// https://www.beesmygod.com/significant-colors-in-bloodborne/

func Bloodborne() *Theme {
	return &Theme{
		Default:    Style{Bg: lipgloss.Color("#24283b"), Fg: lipgloss.Color("#c0caf5")},
		WrapMarker: Style{Fg: lipgloss.Color("#efefef")},

		Headerline:       Style{Bg: lipgloss.Color("#1f2335"), Fg: lipgloss.Color("#c0caf5")},
		HeaderlineWinNum: Style{Bg: lipgloss.Color("#181b29"), Fg: lipgloss.Color("#c0caf5")},

		Gutter: Style{Bg: lipgloss.Color("#24283b")},

		captures: map[string]Style{
			"keyword.control.import": Style{Fg: lipgloss.Color("#a12233")},
		},
	}
}
