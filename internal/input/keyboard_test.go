package input

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestResolveNormalModePrefix(t *testing.T) {
	k := NewKeyState()
	k.ResolveNormalModeSequence("1")
	k.ResolveNormalModeSequence("2")
	k.ResolveNormalModeSequence("3")
	k.ResolveNormalModeSequence("a")
	assert.Equal(t, []string{"1", "2", "3"}, k.prefixKeys)

	// only if a digit starts the sequence
	k = NewKeyState()
	k.ResolveNormalModeSequence("a")
	k.ResolveNormalModeSequence("2")
	k.ResolveNormalModeSequence("3")
	assert.Empty(t, k.prefixKeys)
}

func TestResolveNormalModeRootAction(t *testing.T) {
	k := NewKeyState()
	node := k.ResolveNormalModeSequence("l")
	assert.Equal(t, "shiftSelectionForward", node.command)

	// not found
	k = NewKeyState()
	node = k.ResolveNormalModeSequence("z")
	assert.Nil(t, node)
}

func TestResolveNormalModeNestedAction(t *testing.T) {
	k := NewKeyState()
	node := k.ResolveNormalModeSequence("space")
	assert.NotNil(t, node)

	node = k.ResolveNormalModeSequence("f")
	assert.Equal(t, "File", node.name)

	node = k.ResolveNormalModeSequence("w")
	assert.Equal(t, "file.write", node.command)
}
