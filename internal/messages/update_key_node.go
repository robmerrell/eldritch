package messages

import "github.com/robmerrell/eldritch/internal/input"

type UpdateKeyNode struct {
	Title    string
	Children map[string]input.KeyNode
}
