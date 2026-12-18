package widgets

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestTable(t *testing.T) (*AppTable, *int, *TableRow) {
	t.Helper()
	selected := -1
	var picked TableRow
	table := NewAppTable(NewIconCache(),
		[]Column{{Title: "Application"}, {Title: "% CPU", Width: 60}},
		func(i int, row TableRow) {
			selected = i
			picked = row
		},
		nil,
	)
	return table, &selected, &picked
}

func TestAppTableTapSelectsRowAndInvokesCallback(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	table, selected, picked := newTestTable(t)
	table.SetRows([]TableRow{
		{Name: "One", Values: []string{"1.0%"}},
		{Name: "Two", Values: []string{"2.0%"}},
	})
	table.CreateRenderer()

	require.Len(t, table.rowPool, 2)
	table.rowPool[1].Tapped(&fyne.PointEvent{})

	assert.Equal(t, 1, *selected)
	assert.Equal(t, "Two", picked.Name)
	assert.Equal(t, 1, table.Selected())
}

func TestAppTableKeepsRowsWhenDataArrivesBeforeRenderer(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	table, _, _ := newTestTable(t)
	table.SetRows([]TableRow{
		{Name: "Late", Values: []string{"3.0%"}},
	})
	table.CreateRenderer()

	require.Len(t, table.body.Objects, 1)
	assert.False(t, table.emptyWrap.Visible())
}

func TestAppTableShowsEmptyState(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	table, _, _ := newTestTable(t)
	table.CreateRenderer()
	table.SetRows(nil)

	assert.Empty(t, table.body.Objects)
	assert.True(t, table.emptyWrap.Visible())
}
