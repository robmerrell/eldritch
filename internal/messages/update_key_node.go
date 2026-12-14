package messages

import "github.com/robmerrell/eldritch/internal/input"

type UpdateKeyNode struct {
	Children map[string]input.KeyNode
}
