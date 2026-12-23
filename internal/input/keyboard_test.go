package input

import (
	"testing"

	"github.com/robmerrell/eldritch/internal/commands"
	"github.com/stretchr/testify/assert"
)

func TestResolveNormalModePrefix(t *testing.T) {
	k := NewKeyState()
	k.ResolveNormalModeSequence("1")
	k.ResolveNormalModeSequence("2")
	k.ResolveNormalModeSequence("3")
	k.ResolveNormalModeSequence("a")
	assert.Equal(t, []string{"1", "2", "3"}, k.prefixKeys)

	k = NewKeyState()
	k.ResolveNormalModeSequence("2")
	k.ResolveNormalModeSequence("0")
	k.ResolveNormalModeSequence("a")
	assert.Equal(t, []string{"2", "0"}, k.prefixKeys)

	// only if a digit starts the sequence
	k = NewKeyState()
	k.ResolveNormalModeSequence("a")
	k.ResolveNormalModeSequence("2")
	k.ResolveNormalModeSequence("3")
	assert.Empty(t, k.prefixKeys)

	// removes leading 0
	k = NewKeyState()
	k.ResolveNormalModeSequence("0")
	k.ResolveNormalModeSequence("1")
	k.ResolveNormalModeSequence("2")
	k.ResolveNormalModeSequence("a")
	assert.Equal(t, []string{"1", "2"}, k.prefixKeys)
}

func TestPrefix(t *testing.T) {
	k := NewKeyState()
	k.ResolveNormalModeSequence("1")
	k.ResolveNormalModeSequence("2")
	k.ResolveNormalModeSequence("3")
	prefix, found := k.Prefix()
	assert.True(t, found)
	assert.Equal(t, 123, prefix)

	k = NewKeyState()
	k.ResolveNormalModeSequence("a")
	k.ResolveNormalModeSequence("2")
	k.ResolveNormalModeSequence("3")
	prefix, found = k.Prefix()
	assert.False(t, found)
	assert.Equal(t, 0, prefix)
}

func TestResolveNormalModeRootAction(t *testing.T) {
	k := NewKeyState()
	node := k.ResolveNormalModeSequence("l")
	assert.Equal(t, commands.SelectionShiftForward, node.Command)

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
	assert.Equal(t, "File", node.Name)

	node = k.ResolveNormalModeSequence("w")
	assert.Equal(t, commands.None, node.Command)
}
