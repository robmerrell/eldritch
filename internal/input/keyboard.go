package input

import (
	"strconv"
	"strings"
)

type KeyNode struct {
	Name string
	Desc string

	// command to execute or children menu to show. The children should
	// take precedence.
	Command  string
	Children map[string]KeyNode
}

var root = KeyNode{
	Children: map[string]KeyNode{
		"ctrl+c": KeyNode{Command: "app.quit"},

		// selections
		"l": KeyNode{Command: "selection.shiftForward"},
		"L": KeyNode{Command: "selection.extendForward"},

		// leader
		"space": KeyNode{Name: "Space", Children: map[string]KeyNode{
			"b": KeyNode{Name: "Buffer", Children: map[string]KeyNode{
				"n": KeyNode{Name: "Next Buffer", Command: "noop"},
				"p": KeyNode{Name: "Previous Buffer", Command: "noop"},
				"s": KeyNode{Name: "Find Buffer", Command: "noop"},
			}},

			"f": KeyNode{Name: "File", Children: map[string]KeyNode{
				"e": KeyNode{Name: "File Explorer", Command: "noop"},
				"f": KeyNode{Name: "Find File", Command: "noop"},
				"w": KeyNode{Name: "Write File", Command: "noop"},
			}},

			"s": KeyNode{Name: "Surround", Children: map[string]KeyNode{
				"'":  KeyNode{Name: "'..'", Command: "noop"},
				"\"": KeyNode{Name: "\"..\"", Command: "noop"},
				"(":  KeyNode{Name: "(..)", Command: "noop"},
				"<":  KeyNode{Name: "(..)", Command: "noop"},
			}},

			"t": KeyNode{Name: "Tests", Children: map[string]KeyNode{
				"r": KeyNode{Name: "Run Test", Command: "noop"},
				"p": KeyNode{Name: "Run Previous Test", Command: "noop"},
			}},

			"w": KeyNode{Name: "Window", Children: map[string]KeyNode{
				"1": KeyNode{Name: "Window 1", Command: "noop"},
				"2": KeyNode{Name: "Window 2", Command: "noop"},
				"3": KeyNode{Name: "Window 3", Command: "noop"},
				"4": KeyNode{Name: "Window 4", Command: "noop"},
				"h": KeyNode{Name: "Select Left", Command: "noop"},
				"j": KeyNode{Name: "Select Down", Command: "noop"},
				"k": KeyNode{Name: "Select Up", Command: "noop"},
				"l": KeyNode{Name: "Select Right", Command: "noop"},
				"s": KeyNode{Name: "Horiztonal Split", Command: "noop"},
				"v": KeyNode{Name: "Vertical Split", Command: "noop"},
				"q": KeyNode{Name: "Close", Command: "noop"},
			}},
		}},
	},
}

type KeyState struct {
	// The keys that make up the prefix
	prefixKeys []string

	// All keys typed into the sequence
	sequence []string

	// The current set of children to search for the key
	currentChildren map[string]KeyNode
}

// NewKeyState creates a new keystate that can be thrown away after use.
func NewKeyState() *KeyState {
	return &KeyState{prefixKeys: []string{}, sequence: []string{}}
}

// Prefix returns the prefixKeys as an integer and a bool signalling if a prefix was present or not.
func (k *KeyState) Prefix() (int, bool) {
	if len(k.prefixKeys) == 0 {
		return 0, false
	}

	joined := strings.Join(k.prefixKeys, "")
	num, err := strconv.Atoi(joined)
	if err != nil {
		return 0, false
	}

	return num, true
}

func isAsciiDigit(key string) bool {
	return len(key) == 1 && key[0] >= '0' && key[0] <= '9'
}

// ResolveNormalModeSequence takes a key and returns a node. If the node returns
// children then render a menu, if not then perform the command.
func (k *KeyState) ResolveNormalModeSequence(key string) *KeyNode {
	// accumulate digits
	leadingZero := key == "0" && len(k.prefixKeys) == 0
	leadingNum := len(k.sequence) == 0 || isAsciiDigit(k.sequence[0])
	if isAsciiDigit(key) && !leadingZero && leadingNum {
		k.prefixKeys = append(k.prefixKeys, key)
	}

	k.sequence = append(k.sequence, key)

	children := k.currentChildren
	if children == nil {
		children = root.Children
	}

	node, found := children[key]
	if !found {
		return nil
	}

	k.currentChildren = node.Children
	return &node
}
