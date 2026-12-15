package input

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

		// leader
		"space": KeyNode{Name: "Space", Children: map[string]KeyNode{
			"b": KeyNode{Name: "Buffer", Children: map[string]KeyNode{
				"n": KeyNode{Name: "Next", Command: "buffer.next"},
				"p": KeyNode{Name: "Previous", Command: "buffer.previous"},
				"s": KeyNode{Name: "Find", Command: "buffer.find"},
			}},

			"f": KeyNode{Name: "File", Children: map[string]KeyNode{
				"e": KeyNode{Name: "File Explorer", Command: "file.explore"},
				"f": KeyNode{Name: "Find File", Command: "file.find"},
				"w": KeyNode{Name: "Write", Command: "file.write"},
			}},

			"w": KeyNode{Name: "Window", Children: map[string]KeyNode{
				"h": KeyNode{Name: "Select Left", Command: "window.select_left"},
				"j": KeyNode{Name: "Select Down", Command: "window.select_down"},
				"k": KeyNode{Name: "Select Up", Command: "window.select_up"},
				"l": KeyNode{Name: "Select Right", Command: "window.select_right"},
				"s": KeyNode{Name: "H. Split", Command: "window.hsplit"},
				"v": KeyNode{Name: "V. Split", Command: "window.vsplit"},
				"q": KeyNode{Name: "Close", Command: "window.close"},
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

// isAsciiDigit returns if the key is positive ascii digit.
func isPositiveDigit(key string) bool {
	return len(key) == 1 && key[0] >= '1' && key[0] <= '9'
}

// ResolveNormalModeSequence takes a key and returns a node. If the node returns
// children then render a menu, if not then perform the command.
func (k *KeyState) ResolveNormalModeSequence(key string) *KeyNode {
	// accumulate digits
	if (len(k.sequence) == 0 || isPositiveDigit(k.sequence[0])) && isPositiveDigit(key) {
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
