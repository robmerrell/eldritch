package syntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParsesCorrectly(t *testing.T) {
	p, err := NewParser([]byte("package main\n\nvar a = 1"), "go")
	assert.NoError(t, err)
	assert.Greater(t, len(p.captureNames), 1)
}

func TestClose(t *testing.T) {
	p, err := NewParser([]byte("package main"), "go")
	assert.NoError(t, err)
	assert.NotNil(t, p.highlightQuery)
	assert.NotNil(t, p.tree)

	p.Close()

	// shouldn't crash
	p = &Parser{}
	p.Close()
}

func TestHighlights(t *testing.T) {
	testCode := "package demo; func (piece *Piece) Split(offset int) error { return nil }"

	p, err := NewParser([]byte(testCode), "go")
	assert.NoError(t, err)

	spans := p.highlights(0, uint(len(testCode)))
	expected := []Span{
		{Start: 0, End: 7, Capture: "keyword.control.import"},
		{Start: 8, End: 12, Capture: "namespace"},
		{Start: 12, End: 13, Capture: "punctuation.delimiter"},
		{Start: 14, End: 18, Capture: "keyword.function"},
		{Start: 19, End: 20, Capture: "punctuation.bracket"},
		{Start: 20, End: 25, Capture: "variable.parameter"},
		{Start: 26, End: 27, Capture: "operator"},
		{Start: 27, End: 32, Capture: "type"},
		{Start: 32, End: 33, Capture: "punctuation.bracket"},
		{Start: 34, End: 39, Capture: "function.method.public"},
		{Start: 39, End: 40, Capture: "punctuation.bracket"},
		{Start: 40, End: 46, Capture: "variable.parameter"},
		{Start: 47, End: 50, Capture: "type.builtin"},
		{Start: 50, End: 51, Capture: "punctuation.bracket"},
		{Start: 52, End: 57, Capture: "type.builtin"},
		{Start: 58, End: 59, Capture: "punctuation.bracket"},
		{Start: 60, End: 66, Capture: "keyword.control.return"},
		{Start: 67, End: 70, Capture: "constant.builtin"},
		{Start: 71, End: 72, Capture: "punctuation.bracket"},
	}
	assert.Equal(t, expected, spans)
}

func TestSyntaxCaptures(t *testing.T) {
	testCode := "package a; var b = 1"

	p, err := NewParser([]byte(testCode), "go")
	assert.NoError(t, err)

	captures := p.SyntaxCaptures(0, uint(len(testCode)))

	expected := []string{
		"keyword.control.import",
		"keyword.control.import",
		"keyword.control.import",
		"keyword.control.import",
		"keyword.control.import",
		"keyword.control.import",
		"keyword.control.import",
		"",
		"namespace",
		"punctuation.delimiter",
		"",
		"keyword.storage.type",
		"keyword.storage.type",
		"keyword.storage.type",
		"",
		"variable",
		"",
		"operator",
		"",
		"constant.numeric.integer",
	}
	assert.Equal(t, expected, captures)
}
