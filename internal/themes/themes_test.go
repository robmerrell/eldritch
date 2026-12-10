package themes

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
)

func TestStyleMergeColors(t *testing.T) {
	s := Style{
		Bg:        lipgloss.Color("#0000ff"),
		Fg:        lipgloss.Color("#0000aa"),
		Underline: lipgloss.Color("#0000dd"),
	}

	// background
	s.merge(Style{Bg: lipgloss.Color("#ff0000")})
	assert.Equal(t, lipgloss.Color("#ff0000"), s.Bg)
	assert.Equal(t, lipgloss.Color("#0000aa"), s.Fg)
	assert.Equal(t, lipgloss.Color("#0000dd"), s.Underline)

	// foreground
	s.merge(Style{Fg: lipgloss.Color("#00ff00")})
	assert.Equal(t, lipgloss.Color("#ff0000"), s.Bg)
	assert.Equal(t, lipgloss.Color("#00ff00"), s.Fg)
	assert.Equal(t, lipgloss.Color("#0000dd"), s.Underline)

	// underline
	s.merge(Style{Underline: lipgloss.Color("#ffffff")})
	assert.Equal(t, lipgloss.Color("#ff0000"), s.Bg)
	assert.Equal(t, lipgloss.Color("#00ff00"), s.Fg)
	assert.Equal(t, lipgloss.Color("#ffffff"), s.Underline)
}

func TestStyleMergeBooleans(t *testing.T) {
	// once bools are true they are always true
	s := Style{italic: true, bold: false}
	s.merge(Style{italic: false, bold: true})

	assert.True(t, s.italic)
	assert.True(t, s.bold)
}

func TestStylePrecedence(t *testing.T) {
	theme := &Theme{
		Default:       Style{Bg: lipgloss.Color("#ff0000"), Fg: lipgloss.Color("#0000ff")},
		SelectionHead: Style{Bg: lipgloss.Color("#0000ff"), Fg: lipgloss.Color("#0000ee")},
		SelectionTail: Style{Bg: lipgloss.Color("#0000aa"), Fg: lipgloss.Color("#0000bb")},
		Error:         Style{Underline: lipgloss.Color("#778899")},
		captures: map[string]Style{
			"keyword": Style{Fg: lipgloss.Color("#000001")},
		},
	}

	var style lipgloss.Style

	// capture only
	style = theme.Style(StyleOpt{Capture: "keyword"})
	assert.Equal(t, lipgloss.Color("#000001"), style.GetForeground())

	// capture + selection
	style = theme.Style(StyleOpt{Capture: "keyword", SelectionHead: true})
	assert.Equal(t, lipgloss.Color("#0000ee"), style.GetForeground())
	assert.Equal(t, lipgloss.Color("#0000ff"), style.GetBackground())
	assert.False(t, style.GetUnderline())

	// preserve underline
	style = theme.Style(StyleOpt{Capture: "keyword", Error: true, SelectionHead: true})
	assert.Equal(t, lipgloss.Color("#0000ee"), style.GetForeground())
	assert.Equal(t, lipgloss.Color("#0000ff"), style.GetBackground())
	assert.True(t, style.GetUnderline())
}

func TestCaptureStyleFallbacks(t *testing.T) {
	theme := &Theme{
		Default: Style{Bg: lipgloss.Color("#ff0000"), Fg: lipgloss.Color("#0000ff")},
		captures: map[string]Style{
			"single":  Style{Fg: lipgloss.Color("#000001")},
			"one.two": Style{Fg: lipgloss.Color("#000002")},
		},
	}

	var s Style

	// exact match
	s = theme.captureStyle("one.two")
	assert.Equal(t, lipgloss.Color("#000002"), s.Fg)

	// missing one segment
	s = theme.captureStyle("one.two.three")
	assert.Equal(t, lipgloss.Color("#000002"), s.Fg)

	// missing all but one segment
	s = theme.captureStyle("single.double.triple")
	assert.Equal(t, lipgloss.Color("#000001"), s.Fg)

	// no matches default
	s = theme.captureStyle("does.not.match")
	assert.Equal(t, lipgloss.Color("#0000ff"), s.Fg)

}
