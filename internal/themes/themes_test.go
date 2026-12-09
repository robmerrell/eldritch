package themes

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
)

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
