package themes

import "charm.land/lipgloss/v2"

func Light() *Theme {
	var (
		parchment = lipgloss.Color("#f5f2ec") // background
		ink       = lipgloss.Color("#3a3946") // default text
		strong    = lipgloss.Color("#1c1b22") // bold structural text
		faded     = lipgloss.Color("#7d7890") // comments, strings
		arcane    = lipgloss.Color("#2f5f9e") // keywords, constants, builtins, parameters
		lantern   = lipgloss.Color("#6a4ca3") // types
		slate     = lipgloss.Color("#535d7e") // struct fields
		grave     = lipgloss.Color("#bdb8c6") // line numbers, wrap marker
		steel     = lipgloss.Color("#c3d3e6") // selection tail
	)

	return &Theme{
		Default:    Style{Bg: parchment, Fg: ink},
		WrapMarker: Style{Fg: grave},

		Headerline:       Style{Bg: lipgloss.Color("#e8e3da"), Fg: ink},
		HeaderlineWinNum: Style{Bg: lipgloss.Color("#ddd6ca"), Fg: ink},

		Gutter: Style{Bg: parchment, Fg: grave},

		SelectionHead: Style{Bg: ink, Fg: parchment},
		SelectionTail: Style{Bg: steel},

		Error:   Style{Underline: lipgloss.Color("#b02a3c")},
		Warning: Style{Underline: lipgloss.Color("#b0611c")},

		WhichKey:       Style{Bg: lipgloss.Color("#ebe6dc"), Fg: ink},
		WhichKeyBorder: Style{Bg: lipgloss.Color("#ebe6dc"), Fg: lipgloss.Color("#cfc7b8")},
		WhichKeyTitle:  Style{Bg: lipgloss.Color("#ebe6dc"), Fg: faded},
		WhichKeyKey:    Style{Bg: lipgloss.Color("#ebe6dc"), Fg: arcane, bold: true},
		WhichKeyGroup:  Style{Bg: lipgloss.Color("#ebe6dc"), Fg: lantern},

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
