package themes

import "charm.land/lipgloss/v2"

// A minimal dark theme in the style of nano emacs, using colors sorta yoinked from Bloodborne.
// https://www.beesmygod.com/significant-colors-in-bloodborne/
func Dark() *Theme {
	var (
		night     = lipgloss.Color("#24283b")
		text      = lipgloss.Color("#c0caf5")
		strong    = lipgloss.Color("#e4e8fb")
		faded     = lipgloss.Color("#6c7496")
		arcane    = lipgloss.Color("#8aa9d6")
		lantern   = lipgloss.Color("#a58fd6")
		slate     = lipgloss.Color("#a9b1d6")
		grave     = lipgloss.Color("#4c5373")
		steel     = lipgloss.Color("#3b5274")
		paleblood = lipgloss.Color("#c0caf5")
	)

	return &Theme{
		Default:    Style{Bg: night, Fg: text},
		WrapMarker: Style{Fg: grave},

		Headerline:       Style{Bg: lipgloss.Color("#1f2335"), Fg: text},
		HeaderlineWinNum: Style{Bg: lipgloss.Color("#181b29"), Fg: text},

		Gutter: Style{Bg: night, Fg: grave},

		SelectionHead: Style{Bg: paleblood, Fg: night},
		SelectionTail: Style{Bg: steel},

		Error:   Style{Underline: lipgloss.Color("#e06474")},
		Warning: Style{Underline: lipgloss.Color("#d99a5e")},

		WhichKey:       Style{Bg: lipgloss.Color("#1b1f2e"), Fg: text},
		WhichKeyBorder: Style{Bg: lipgloss.Color("#1b1f2e"), Fg: lipgloss.Color("#3b4261")},
		WhichKeyTitle:  Style{Bg: lipgloss.Color("#1b1f2e"), Fg: faded},
		WhichKeyKey:    Style{Bg: lipgloss.Color("#1b1f2e"), Fg: arcane, bold: true},
		WhichKeyGroup:  Style{Bg: lipgloss.Color("#1b1f2e"), Fg: lantern},

		captures: map[string]Style{
			"keyword":               {Fg: arcane},
			"constant":              {Fg: arcane},
			"function.builtin":      {Fg: arcane},
			"variable.parameter":    {Fg: arcane, bold: true},
			"type":                  {Fg: lantern},
			"function":              {Fg: strong, bold: true},
			"variable.other.member": {Fg: slate},
			"string":                {Fg: faded},
			"comment":               {Fg: faded, italic: true},
		},
	}
}
