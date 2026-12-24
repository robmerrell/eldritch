package buffer

// How selections and positioning work within the buffer:
//
// The selection exists on a point and inserting is done before the beginning point
// of the selection and appending done after the end point.
//
// imagine the line of text in a buffer and S representing the selection point on that line:
// hello world
//     S
//
// The selection x (0 indexed) is 4.
//
// If I insert the character "x" at this point we would end up with:
// hellxo world
//
// This also means that the selection can be further ahead on the line than the last character:
// hello world
//            S
//
// the letter "d" is at x 10, but the selection is at 11. Inserting "x" here would give
// hello worldx
//             S

import (
	"errors"
	"os"

	"github.com/rivo/uniseg"
	"github.com/robmerrell/eldritch/internal/syntax"
)

// errors
var ErrNotFileBackedBuffer = errors.New("Not a file backed buffer")

type Coords struct {
	Line int
	Col  int
}

// Buffer is the backing structure for an editable document.
type Buffer struct {
	contents *PieceTree

	// syntax highlight handling for the buffer
	parser *syntax.Parser

	// the file backing the buffer, if backed by a file.
	backingFile *string

	// optional name of the buffer
	name *string

	// has the buffer changed
	dirty bool

	// buffer settings
	tabWidth int
}

// NewBuffer creates a new buffer with default options.
func NewBuffer() *Buffer {
	b := &Buffer{
		contents: NewPieceTree([]byte("\n")),
		tabWidth: 4,
	}

	return b
}

// NewBufferWithFile creates a new file backed buffer.
func NewBufferWithFile(filePath string) (*Buffer, error) {
	buffer := NewBuffer()
	err := buffer.LoadFile(filePath)

	return buffer, err
}

// Must be called for CGO bits to clean themselves up.
func (b *Buffer) Close() {
	if b.parser != nil {
		b.parser.Close()
	}
}

// AssignName gives the buffer a name
func (b *Buffer) AssignName(name string) {
	b.name = &name
}

// LoadFile loads a file into the buffer
func (b *Buffer) LoadFile(filePath string) error {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	b.backingFile = &filePath
	b.contents = NewPieceTree(bytes)

	filetype := "go"
	return b.SetSyntax(filetype)
}

// SetSyntax sets and initializes syntax for the given filetype.
func (b *Buffer) SetSyntax(filetype string) error {
	contents, err := b.contents.Contents()
	if err != nil {
		return err
	}

	syntaxParser, err := syntax.NewParser(contents, filetype)
	if err != nil {
		return err
	}

	b.parser = syntaxParser

	return nil
}

// Contents returns all contents for a buffer.
func (b *Buffer) Contents() ([]byte, error) {
	return b.contents.Contents()
}

// ViewportCell holds an individual rendered cell with the specified width. The
// width is important for characters like the flag emoji that take up more than a
// single column.
type ViewportCell struct {
	Grapheme         []byte
	Width            int
	Capture          string
	StartOffset      int // starting char offset for all contents
	LocalStartOffset int // starting char offset within the viewport
}

// ViewportLine holds the visual representation of the line. This includes wrapping
// so that if wrapping is desired and the line is longer than the width we would
// return multiple ViewportLines where "Wrapped" is true for the subsequent wrapped lines.
type ViewportLine struct {
	LineNumber     int
	ContinuingWrap bool
	Cells          []ViewportCell
}

// Viewport represents a section of a buffer contents that has both contents
// and the syntax highlighting markers included.
type Viewport struct {
	Lines []ViewportLine
}

// ContentViewport gets the viewport starting at the offset and the display is
// width x height
func (b *Buffer) ContentViewport(startLine, width, height int) (*Viewport, error) {
	start, err := b.contents.CoordsToOffset(Coords{Line: startLine, Col: 1})
	if err != nil {
		return nil, err
	}

	end := start + (width * height)

	contents, err := b.contents.BoundedContents(start, end)
	if err != nil {
		return nil, err
	}

	captures := b.parser.SyntaxCaptures(uint(start), uint(end))

	cells := make([]ViewportCell, 0, len(contents))

	// turn the bytes into cells
	state := -1
	offsetCounter := start
	col := 0
	for len(contents) > 0 {
		var charWidth int
		var char []byte
		char, contents, charWidth, state = uniseg.FirstGraphemeCluster(contents, state)

		localOffset := offsetCounter - start

		// handle tabstops
		if char[0] == '\t' {
			charWidth = b.tabWidth - (col % b.tabWidth)
		}

		if char[0] == '\n' {
			col = 0
		} else {
			col += charWidth
		}

		cells = append(cells, ViewportCell{
			Grapheme:         char,
			Width:            charWidth,
			Capture:          captures[localOffset],
			StartOffset:      offsetCounter,
			LocalStartOffset: localOffset,
		})

		offsetCounter += len(char)
	}

	// wrap the cells into viewport lines
	// height + 25% is a guess to account for line wrapping
	cap := int(float64(height) * 1.25)
	lines := make([]ViewportLine, 0, cap)

	// the last index we used in the range
	prevIndex := 0
	lineNum := startLine
	lineWidth := 0
	continuingWrap := false
	for i, cell := range cells {
		// explicit newline
		if cell.Grapheme[0] == '\n' {
			lines = append(lines, ViewportLine{
				LineNumber:     lineNum,
				ContinuingWrap: continuingWrap,
				Cells:          cells[prevIndex : i+1],
			})

			lineNum += 1
			lineWidth = 0
			prevIndex = i + 1
			continuingWrap = false
		} else {
			// wrapped line
			if lineWidth+cell.Width >= width {
				lines = append(lines, ViewportLine{
					LineNumber:     lineNum,
					ContinuingWrap: continuingWrap,
					Cells:          cells[prevIndex:i],
				})

				prevIndex = i

				// if we're continuing a wrapped line add 2 for the marker
				lineWidth = 2

				// we want to continue for the next chunk of cells
				continuingWrap = true
			}

			lineWidth += cell.Width
		}
	}

	return &Viewport{Lines: lines}, nil
}

// ContentsForSize returns all of the contents for the given width and height starting
// at a line.
func (b *Buffer) contentsForSize(startLine, width, height int) ([]byte, error) {
	start, err := b.contents.CoordsToOffset(Coords{Line: startLine, Col: 1})
	if err != nil {
		return nil, err
	}

	end := start + (width * height)

	return b.contents.BoundedContents(start, end)
}

// CountNewlines counts the number of newlines in the buffer contents.
func (b *Buffer) CountNewlines() int {
	return b.contents.CountNewlines()
}

// NextOffset returns the next grapheme offset after the given offset.
func (b *Buffer) NextOffset(offset int) (int, error) {
	if offset < 0 || offset >= b.contents.Len() {
		return offset, ErrInvalidOffset
	}

	// use 64 as a guess. I don't think there are bigger than that...
	contents, err := b.contents.BoundedContents(offset, offset+64)
	if err != nil {
		return 0, err
	}

	char, _, _, _ := uniseg.FirstGraphemeCluster(contents, -1)
	next := offset + len(char)
	if next >= b.contents.Len() {
		return offset, nil
	}

	return next, nil
}

// PreviousOffset returns the grapheme offset before the given offset.
func (b *Buffer) PreviousOffset(offset int) (int, error) {
	if offset < 0 || offset >= b.contents.Len() {
		return offset, ErrInvalidOffset
	}

	// use 64 as a guess. I don't think there are bigger than that...
	contents, err := b.contents.BoundedContents(offset-64, offset)
	if err != nil {
		return 0, err
	}

	state := -1
	chars := make([][]byte, 0, 64)
	for len(contents) > 0 {
		var char []byte
		char, contents, _, state = uniseg.FirstGraphemeCluster(contents, state)
		chars = append(chars, char)
	}

	if len(chars) == 0 {
		return 0, nil
	}

	last := chars[len(chars)-1]
	prev := offset - len(last)
	return prev, nil
}

// LineLen returns the grapheme count in the line.
func (b *Buffer) LineLen(line int) (int, error) {
	start, err := b.contents.CoordsToOffset(Coords{Line: line, Col: 1})
	if err != nil {
		return 0, err
	}

	next, err := b.contents.CoordsToOffset(Coords{Line: line + 1, Col: 1})
	if err != nil {
		return 0, err
	}

	contents, err := b.contents.BoundedContents(start, next)
	if err != nil {
		return 0, err
	}

	state := -1
	count := 0
	for len(contents) > 0 {
		_, contents, _, state = uniseg.FirstGraphemeCluster(contents, state)
		count += 1
	}

	return count, nil
}

// OffsetToCoords converts a document offset to coordinates.
func (b *Buffer) OffsetToCoords(offset int) Coords {
	return b.contents.OffsetToCoords(offset)
}

// OffsetToCoords converts a document offset to coordinates.
func (b *Buffer) CoordsToOffset(coords Coords) (int, error) {
	return b.contents.CoordsToOffset(coords)
}
