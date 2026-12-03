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

	contents, err := buffer.ContentsForSize(1, 100, 100)
	assert.NoError(t, err)
	assert.Equal(t, []byte("line 1\nline 2\nline 3\n"), contents)

	contents, err = buffer.ContentsForSize(2, 100, 100)
	assert.NoError(t, err)
	assert.Equal(t, []byte("line 2\nline 3\n"), contents)

	contents, err = buffer.ContentsForSize(3, 100, 100)
	assert.NoError(t, err)
	assert.Equal(t, []byte("line 3\n"), contents)

	contents, err = buffer.ContentsForSize(4, 100, 100)
	assert.NoError(t, err)
	assert.Nil(t, contents)

	contents, err = buffer.ContentsForSize(0, 100, 100)
	assert.Error(t, err)
}
