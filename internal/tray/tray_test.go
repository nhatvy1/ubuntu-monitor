package tray

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"monitor/internal/metrics"
)

func TestBuildMenuIsCompactAndWiresActions(t *testing.T) {
	var shown, quit int
	tray := &Tray{cb: Callbacks{
		Show: func() { shown++ },
		Quit: func() { quit++ },
	}}

	menu := tray.buildMenu(metrics.Snapshot{
		CPU:    metrics.CPUStats{Total: 42},
		Memory: metrics.MemStats{Total: 16 << 30, Used: 8 << 30, UsedPercent: 50},
		Disk:   metrics.DiskStats{ReadBps: 1 << 20, WriteBps: 1 << 19},
	})

	// Summary (2 disabled lines), separator, Open, Quit.
	require.LessOrEqual(t, len(menu.Items), 5, "tray menu should stay short")
	assert.True(t, menu.Items[0].Disabled)
	assert.Contains(t, menu.Items[0].Label, "42%")
	assert.Contains(t, menu.Items[0].Label, "Memory")
	assert.True(t, menu.Items[1].Disabled)
	assert.Contains(t, menu.Items[1].Label, "Disk")
	assert.True(t, menu.Items[2].IsSeparator)

	for _, item := range menu.Items {
		assert.NotContains(t, strings.ToLower(item.Label), "top cpu")
		assert.NotContains(t, strings.ToLower(item.Label), "top memory")
		assert.NotContains(t, item.Label, "▇")
	}

	var open, quitItem *fyne.MenuItem
	for _, item := range menu.Items {
		switch item.Label {
		case "Open Activity Monitor":
			open = item
		case "Quit":
			quitItem = item
		}
	}
	require.NotNil(t, open)
	require.NotNil(t, quitItem)

	open.Action()
	assert.Equal(t, 1, shown)
	quitItem.Action()
	assert.Equal(t, 1, quit)
}

func TestSignatureTracksOverviewValues(t *testing.T) {
	a := metrics.Snapshot{CPU: metrics.CPUStats{Total: 10}, Memory: metrics.MemStats{Used: 4 << 30}}
	b := a
	assert.Equal(t, signature(a), signature(b))

	b.CPU.Total = 25
	assert.NotEqual(t, signature(a), signature(b))

	c := a
	c.Disk.ReadBps = 3 << 20
	assert.NotEqual(t, signature(a), signature(c))
}
