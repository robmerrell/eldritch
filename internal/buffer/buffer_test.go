package buffer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBufferWithBadFile(t *testing.T) {
	_, err := NewBufferWithFile("badfile")
	assert.NotNil(t, err)
}

func TestBufferWithFile(t *testing.T) {
	buffer, err := NewBufferWithFile("testdata/file.txt")
	assert.Nil(t, err)
	defer buffer.Close()

	contents, err := buffer.contents.Contents()
	assert.NoError(t, err)

	assert.Equal(t, "testdata/file.txt", *buffer.backingFile)
	assert.Equal(t, []byte("line 1\nline 2\nline 3\n"), contents)
}

func TestContentsForSize(t *testing.T) {
	buffer, err := NewBufferWithFile("testdata/file.txt")
	assert.Nil(t, err)
	defer buffer.Close()

	contents, err := buffer.contentsForSize(1, 100, 100)
	assert.NoError(t, err)
	assert.Equal(t, []byte("line 1\nline 2\nline 3\n"), contents)

	contents, err = buffer.contentsForSize(2, 100, 100)
	assert.NoError(t, err)
	assert.Equal(t, []byte("line 2\nline 3\n"), contents)

	contents, err = buffer.contentsForSize(3, 100, 100)
	assert.NoError(t, err)
	assert.Equal(t, []byte("line 3\n"), contents)

	contents, err = buffer.contentsForSize(4, 100, 100)
	assert.NoError(t, err)
	assert.Nil(t, contents)

	contents, err = buffer.contentsForSize(0, 100, 100)
	assert.Error(t, err)
}

func TestNextOffset(t *testing.T) {
	buffer, err := NewBufferWithFile("testdata/file.txt")
	assert.NoError(t, err)
	defer buffer.Close()

	// beginning
	next, err := buffer.NextOffset(0)
	assert.NoError(t, err)
	assert.Equal(t, 1, next)

	// middle
	next, err = buffer.NextOffset(10)
	assert.NoError(t, err)
	assert.Equal(t, 11, next)

	// end - 1
	next, err = buffer.NextOffset(19)
	assert.NoError(t, err)
	assert.Equal(t, 20, next)

	// end
	next, err = buffer.NextOffset(20)
	assert.NoError(t, err)
	assert.Equal(t, 20, next)

	// past end
	next, err = buffer.NextOffset(21)
	assert.Error(t, err)

}

func TestPreviousOffset(t *testing.T) {
	buffer, err := NewBufferWithFile("testdata/file.txt")
	assert.NoError(t, err)
	defer buffer.Close()

	// end
	prev, err := buffer.PreviousOffset(20)
	assert.NoError(t, err)
	assert.Equal(t, 19, prev)

	// beginning
	prev, err = buffer.PreviousOffset(0)
	assert.NoError(t, err)
	assert.Equal(t, 0, prev)

	// beginning + 1
	prev, err = buffer.PreviousOffset(1)
	assert.NoError(t, err)
	assert.Equal(t, 0, prev)

	// middle
	prev, err = buffer.PreviousOffset(10)
	assert.NoError(t, err)
	assert.Equal(t, 9, prev)
}

func TestLineLen(t *testing.T) {
	buffer, err := NewBufferWithFile("testdata/file.txt")
	assert.NoError(t, err)
	defer buffer.Close()

	count, err := buffer.LineLen(1)
	assert.NoError(t, err)
	assert.Equal(t, 7, count)

	count, err = buffer.LineLen(0)
	assert.Error(t, err)

	count, err = buffer.LineLen(10)
	assert.Error(t, err)
}

func cellStr(cells []ViewportCell) string {
	str := ""

	for _, c := range cells {
		str += string(c.Grapheme)
	}

	return str
}

func TestContentViewportOffset(t *testing.T) {
	buffer, err := NewBufferWithFile("testdata/testfile.go")
	assert.Nil(t, err)
	defer buffer.Close()

	viewport, err := buffer.ContentViewport(3, 100, 100)
	assert.NoError(t, err)

	// viewport starts at the 'import "fmt"' line
	assert.Equal(t, "import \"fmt\"\n", cellStr(viewport.Lines[0].Cells))
}

func TestContentViewportLines(t *testing.T) {
	buffer, err := NewBufferWithFile("testdata/testfile.go")
	assert.Nil(t, err)
	defer buffer.Close()

	viewport, err := buffer.ContentViewport(1, 100, 100)
	assert.NoError(t, err)

	assert.Len(t, viewport.Lines, 7)
	for _, line := range viewport.Lines {
		assert.False(t, line.ContinuingWrap)
		assert.Greater(t, line.LineNumber, 0)
	}

	// empty lines should have 1 cell
	assert.Len(t, viewport.Lines[1].Cells, 1)
}

func TestContentViewportLineWrap(t *testing.T) {
	buffer, err := NewBufferWithFile("testdata/testfile.go")
	assert.Nil(t, err)
	defer buffer.Close()

	viewport, err := buffer.ContentViewport(1, 9, 100)
	assert.NoError(t, err)

	assert.Len(t, viewport.Lines, 13)
	assert.False(t, viewport.Lines[0].ContinuingWrap)
	assert.True(t, viewport.Lines[1].ContinuingWrap)
	assert.False(t, viewport.Lines[2].ContinuingWrap)
}

func TestContnetViewportCellCapture(t *testing.T) {
	buffer, err := NewBufferWithFile("testdata/testfile.go")
	assert.Nil(t, err)
	defer buffer.Close()

	viewport, err := buffer.ContentViewport(1, 100, 100)
	assert.NoError(t, err)

	assert.Equal(t, "keyword.control.import", viewport.Lines[0].Cells[0].Capture)
	assert.Equal(t, "keyword.control.import", viewport.Lines[0].Cells[1].Capture)

	assert.Equal(t, "namespace", viewport.Lines[0].Cells[10].Capture)
}

func TestContentViewportTabWrapping(t *testing.T) {
	buffer, err := NewBufferWithFile("testdata/tabfile.txt")
	assert.Nil(t, err)
	defer buffer.Close()

	viewport, err := buffer.ContentViewport(1, 15, 100)
	assert.NoError(t, err)

	assert.Len(t, viewport.Lines, 3)
}
