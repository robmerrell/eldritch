package tui

import (
	"testing"

	"github.com/robmerrell/eldritch/internal/buffer"
	"github.com/robmerrell/eldritch/internal/settings"
	"github.com/stretchr/testify/assert"
)

func TestMergeSelections(t *testing.T) {
	buf, err := buffer.NewBufferWithFile("testdata/file.txt")
	assert.Nil(t, err)
	defer buf.Close()

	view := NewBufferView(buf, &settings.Settings{})

	// no overlap stay separate
	selections := []*buffer.Selection{
		buffer.NewSelection(5, 2, 0),
		buffer.NewSelection(12, 9, 0),
	}
	view.selections = selections
	view.mergeSelections()
	assert.Equal(t, selections, view.selections)

	// touching stay the same
	selections = []*buffer.Selection{
		buffer.NewSelection(5, 2, 0),
		buffer.NewSelection(9, 6, 0),
	}
	view.selections = selections
	view.mergeSelections()
	assert.Equal(t, selections, view.selections)

	// end up sorted
	selections = []*buffer.Selection{
		buffer.NewSelection(9, 6, 0),
		buffer.NewSelection(5, 2, 0),
	}
	view.selections = selections
	view.mergeSelections()
	assert.Equal(t, selections, []*buffer.Selection{
		buffer.NewSelection(5, 2, 0),
		buffer.NewSelection(9, 6, 0),
	})

	// combine overlapping selections
	selections = []*buffer.Selection{
		buffer.NewSelection(9, 4, 0),
		buffer.NewSelection(5, 2, 0),
	}
	view.selections = selections
	view.mergeSelections()
	assert.Equal(t, []*buffer.Selection{
		buffer.NewSelection(9, 2, 0),
	}, view.selections)

	// combine completely contained selections
	selections = []*buffer.Selection{
		buffer.NewSelection(12, 0, 0),
		buffer.NewSelection(5, 3, 0),
	}
	view.selections = selections
	view.mergeSelections()
	assert.Equal(t, []*buffer.Selection{
		buffer.NewSelection(12, 0, 0),
	}, view.selections)

	// combine matching collapsed selections
	selections = []*buffer.Selection{
		buffer.NewSelection(20, 20, 0),
		buffer.NewSelection(20, 20, 0),
	}
	view.selections = selections
	view.mergeSelections()
	assert.Equal(t, []*buffer.Selection{
		buffer.NewSelection(20, 20, 0),
	}, view.selections)

	// combine and keep the direction
	selections = []*buffer.Selection{
		buffer.NewSelection(2, 5, 0),
		buffer.NewSelection(9, 4, 0),
	}
	view.selections = selections
	view.mergeSelections()
	assert.Equal(t, []*buffer.Selection{
		buffer.NewSelection(2, 9, 0),
	}, view.selections)

	/*
		// combine chain of 3 selections
		selections = []*buffer.Selection{
			buffer.NewSelection(3, 0, 0),
			buffer.NewSelection(8, 3, 0),
			buffer.NewSelection(12, 8, 0),
		}
		view.selections = selections
		view.mergeSelections()
		assert.Equal(t, []*buffer.Selection{
			buffer.NewSelection(12, 0, 0),
		}, view.selections)
	*/
}
