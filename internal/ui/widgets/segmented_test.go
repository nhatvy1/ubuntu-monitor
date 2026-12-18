package widgets

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSegmentedCallbacks(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	var calls []int
	s := NewSegmented([]string{"CPU", "Memory", "Disk"}, func(i int) {
		calls = append(calls, i)
	})
	s.Resize(fyne.NewSize(288, 32))
	require.NotNil(t, test.WidgetRenderer(s))

	// Programmatic Select must not notify listeners.
	s.Select(1)
	assert.Equal(t, 1, s.Selected())
	assert.Empty(t, calls)

	s.SetSelected(2)
	assert.Equal(t, []int{2}, calls)

	// Re-selecting the active segment is a no-op.
	s.SetSelected(2)
	assert.Equal(t, []int{2}, calls)
}

func TestSegmentedThumbFollowsSelection(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	s := NewSegmented([]string{"CPU", "Memory", "Disk"}, nil)
	s.Resize(fyne.NewSize(300, 32))
	r, ok := test.WidgetRenderer(s).(*segmentedRenderer)
	require.True(t, ok)

	s.Select(2)
	pos, size := segmentRect(fyne.NewSize(300, 32), 3, 2)
	assert.InDelta(t, pos.X, r.thumb.Position().X, 0.01)
	assert.InDelta(t, size.Width, r.thumb.Size().Width, 0.01)
}
