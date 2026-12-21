package buffer

// Selection works similarly to how I imagine Kakoune and Helix selections work. Instead
// of the primitive text entry point being a cursor it is a selection. Every selection has
// an anchor point and a head point. Inserting is done at the beginning of the selection
// and appending done at the end.
//
// The anchor and head having the same coordinates is a valid state. This is called collapsed
// and this causes the selection to act more like a traditional cursor.
type Selection struct {
	AnchorOffset int
	HeadOffset   int

	// set the column when moving horizontally so we can preserve it when moving vertically.
	PreferredCol int
}

// NewSelection creates a new selection at the given anchor and head.
func NewSelection(headOffset, anchorOffset, preferredCol int) *Selection {
	return &Selection{HeadOffset: headOffset, AnchorOffset: anchorOffset, PreferredCol: preferredCol}
}

func (s *Selection) Min() int {
	return min(s.AnchorOffset, s.HeadOffset)
}

func (s *Selection) Max() int {
	return max(s.AnchorOffset, s.HeadOffset)
}
