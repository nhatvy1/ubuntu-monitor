package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"monitor/internal/format"
	"monitor/internal/metrics"
	uitheme "monitor/internal/ui/theme"
)

func TestQuickTopApps(t *testing.T) {
	apps := []metrics.AppUsage{
		{Name: "Idle", CPU: 0},
		{Name: "Small", CPU: 1},
		{Name: "Big", CPU: 40},
		{Name: "Medium", CPU: 10},
		{Name: "TieSmallMem", CPU: 5, RSS: 1 << 20},
		{Name: "TieBigMem", CPU: 5, RSS: 3 << 20},
		{Name: "Extra", CPU: 15},
	}
	got := quickTopApps(apps)
	require.Len(t, got, 5)
	names := make([]string, len(got))
	for i, a := range got {
		names[i] = a.Name
	}
	assert.Equal(t, []string{"Big", "Extra", "Medium", "TieBigMem", "TieSmallMem"}, names)
}

func TestQuickViewUpdateAndTap(t *testing.T) {
	fyneApp := test.NewApp()
	defer fyneApp.Quit()
	fyneApp.Settings().SetTheme(uitheme.New())

	var opened string
	w := test.NewWindow(nil)
	q := newQuickView(w, QuickViewCallbacks{
		OpenApp: func(name string) { opened = name },
	})

	snap := metrics.Snapshot{
		Time:   time.Now(),
		CPU:    metrics.CPUStats{Total: 42},
		Memory: metrics.MemStats{Total: 16 << 30, Used: 8 << 30, UsedPercent: 50},
		Disk:   metrics.DiskStats{ReadBps: 1 << 20, WriteBps: 1 << 19},
		Apps: []metrics.AppUsage{
			{Name: "Firefox", CPU: 18.4, RSS: 2 << 30},
			{Name: "Idle", CPU: 0},
		},
	}
	q.Update(snap)

	assert.Equal(t, "42%", q.cpuVal.Text)
	assert.Equal(t, format.Bytes(8<<30)+" / "+format.Bytes(16<<30), q.memVal.Text)
	assert.Contains(t, q.diskVal.Text, "R 1M/s")
	assert.Contains(t, q.diskVal.Text, "W 512K/s")

	require.Len(t, q.rows, quickMaxApps)
	assert.Equal(t, "Firefox", q.rows[0].name)
	assert.Equal(t, "18.4%", q.rows[0].cpu)
	assert.Equal(t, format.Bytes(2<<30), q.rows[0].mem)
	assert.True(t, q.rows[0].active)
	for _, row := range q.rows[1:] {
		assert.False(t, row.active)
		assert.Empty(t, row.name)
	}

	cp := &fyne.PointEvent{}
	q.rows[0].Tapped(cp)
	assert.Equal(t, "Firefox", opened)
	q.rows[1].Tapped(cp)
	assert.Equal(t, "Firefox", opened, "empty rows are not clickable")
}
