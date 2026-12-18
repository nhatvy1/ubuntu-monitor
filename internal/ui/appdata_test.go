package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"monitor/internal/metrics"
	"monitor/internal/ui/widgets"
)

func testApps() []metrics.AppUsage {
	return []metrics.AppUsage{
		{Name: "Alpha", Key: "alpha", CPU: 5, RSS: 300, Threads: 3, ReadBps: 100, WriteBps: 10},
		{Name: "Beta", Key: "beta", CPU: 20, RSS: 100, Threads: 9, ReadBps: 50, WriteBps: 200},
		{Name: "Gamma", Key: "gamma", CPU: 10, RSS: 200, Threads: 6, ReadBps: 75, WriteBps: 30},
	}
}

func TestAppListSortsByCPUDescendingByDefault(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	list := newAppList(modeCPU, widgets.NewIconCache())
	list.Update(testApps())

	require.Len(t, list.visible, 3)
	assert.Equal(t, []string{"Beta", "Gamma", "Alpha"}, names(list.visible))
	assert.Equal(t, 1, list.sortCol)
	assert.False(t, list.sortAsc)
}

func TestAppListFiltersByName(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	list := newAppList(modeCPU, widgets.NewIconCache())
	list.Update(testApps())
	list.SetQuery("ga")

	require.Len(t, list.visible, 1)
	assert.Equal(t, "Gamma", list.visible[0].Name)

	list.SetQuery("nothing-matches")
	assert.Empty(t, list.visible)

	list.SetQuery("")
	assert.Len(t, list.visible, 3)
}

func TestAppListSortsByColumnAndTogglesDirection(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	list := newAppList(modeMemory, widgets.NewIconCache())
	list.Update(testApps())

	// Default memory sort is descending RSS.
	assert.Equal(t, []string{"Alpha", "Gamma", "Beta"}, names(list.visible))

	list.onSort(0)
	assert.Equal(t, []string{"Alpha", "Beta", "Gamma"}, names(list.visible))

	list.onSort(0)
	assert.Equal(t, []string{"Gamma", "Beta", "Alpha"}, names(list.visible))
}

func TestAppListSelectAppKeepsSelectionAfterSorting(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	list := newAppList(modeCPU, widgets.NewIconCache())
	list.Update(testApps())

	list.SelectApp("gam")
	assert.Equal(t, "gamma", list.selectedKey)
	assert.Equal(t, 1, list.table.Selected(), "Gamma is second when sorted by CPU")

	list.onSort(0) // alphabetical ascending: Alpha, Beta, Gamma
	assert.Equal(t, 2, list.table.Selected(), "selection follows the application, not the row index")

	list.SelectApp("missing")
	assert.Equal(t, "gamma", list.selectedKey)
}

func TestAppRowsFormatCellsPerMode(t *testing.T) {
	apps := testApps()

	cpuRows := appRows(modeCPU, apps)
	require.Len(t, cpuRows, 3)
	assert.Equal(t, "Alpha", cpuRows[0].Name)
	assert.Equal(t, "5.0%", cpuRows[0].Values[0])
	assert.Equal(t, "300 B", cpuRows[0].Values[1])
	assert.Equal(t, "3", cpuRows[0].Values[2])

	memRows := appRows(modeMemory, apps)
	assert.Equal(t, "300 B", memRows[0].Values[0])

	diskRows := appRows(modeDisk, apps)
	assert.Equal(t, "110 B/s", diskRows[0].Values[0])
	assert.Equal(t, "100 B/s", diskRows[0].Values[1])
}

func names(apps []metrics.AppUsage) []string {
	out := make([]string, len(apps))
	for i, a := range apps {
		out[i] = a.Name
	}
	return out
}
