package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"monitor/internal/metrics"
	"monitor/internal/store"
	uitheme "monitor/internal/ui/theme"
)

// TestRenderScreenshots is a developer aid: SHOT=1 go test ./internal/ui -run TestRenderScreenshots
// writes PNG renders of every tab to /tmp/monitor-shots so the layout can be
// inspected without a display server.
func TestRenderScreenshots(t *testing.T) {
	if os.Getenv("SHOT") == "" {
		t.Skip("set SHOT=1 to render screenshots")
	}
	outDir := "/tmp/monitor-shots"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	fyneApp := test.NewApp()
	defer fyneApp.Quit()
	fyneApp.Settings().SetTheme(uitheme.New())

	history := store.NewHistory(60)
	snap := fixtureSnapshot()
	for i := 0; i < 45; i++ {
		s := snap
		s.CPU.Total = 18 + float64(i%17)
		s.CPU.System = 3 + float64(i%5)
		s.CPU.User = s.CPU.Total - s.CPU.System
		s.Memory.UsedPercent = 42 + float64(i%9)
		s.Disk.ReadBps = float64(i%7) * 1024 * 1024
		s.Disk.WriteBps = float64(i%11) * 512 * 1024
		history.Add(s)
	}
	history.Add(snap)

	a := NewApp(fyneApp, history)
	a.win.Resize(fyne.NewSize(1080, 720))

	a.render(history.All(), snap)
	save(t, a, filepath.Join(outDir, "cpu.png"))

	a.seg.Select(1)
	a.setTab(1)
	a.tabs[1].Update(history.All(), snap)
	save(t, a, filepath.Join(outDir, "memory.png"))

	a.seg.Select(2)
	a.setTab(2)
	a.tabs[2].Update(history.All(), snap)
	save(t, a, filepath.Join(outDir, "disk.png"))

	a.seg.Select(0)
	a.setTab(0)
	a.tabs[0].Update(history.All(), snap)
	save(t, a, filepath.Join(outDir, "cpu-final.png"))
}

// TestRenderQuickViewScreenshot renders the tray quick-view panel without a
// desktop session: SHOT=1 go test ./internal/ui -run TestRenderQuickViewScreenshot
func TestRenderQuickViewScreenshot(t *testing.T) {
	if os.Getenv("SHOT") == "" {
		t.Skip("set SHOT=1 to render the quick view screenshot")
	}
	outDir := "/tmp/monitor-shots"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	fyneApp := test.NewApp()
	defer fyneApp.Quit()
	fyneApp.Settings().SetTheme(uitheme.New())

	snap := fixtureSnapshot()
	w := test.NewWindow(nil)
	q := newQuickView(w, QuickViewCallbacks{})
	w.Resize(fyne.NewSize(quickWidth, quickHeight))
	q.Update(snap)

	img := w.Canvas().Capture()
	f, err := os.Create(filepath.Join(outDir, "quickview.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func save(t *testing.T, a *App, path string) {
	t.Helper()
	img := a.win.Canvas().Capture()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func fixtureSnapshot() metrics.Snapshot {
	apps := []metrics.AppUsage{
		{Name: "Firefox", Key: "firefox", CPU: 18.4, RSS: 2_400_000_000, Threads: 142, Processes: 34, ReadBps: 2_200_000, WriteBps: 900_000},
		{Name: "Visual Studio Code", Key: "code", CPU: 6.1, RSS: 1_300_000_000, Threads: 96, Processes: 28, ReadBps: 800_000, WriteBps: 4_200_000},
		{Name: "Google Chrome", Key: "chrome", CPU: 4.7, RSS: 900_000_000, Threads: 74, Processes: 22, ReadBps: 200_000, WriteBps: 120_000},
		{Name: "GNOME Shell", Key: "shell", CPU: 3.2, RSS: 420_000_000, Threads: 38},
		{Name: "Slack", Key: "slack", CPU: 2.7, RSS: 900_000_000, Threads: 64, ReadBps: 400_000, WriteBps: 260_000},
		{Name: "Telegram", Key: "telegram", CPU: 1.9, RSS: 320_000_000, Threads: 24},
		{Name: "PipeWire", Key: "pipewire", CPU: 0.8, RSS: 46_000_000, Threads: 12},
		{Name: "Files", Key: "files", CPU: 0.4, RSS: 300_000_000, Threads: 16},
		{Name: "Terminal", Key: "term", CPU: 0.3, RSS: 120_000_000, Threads: 9},
		{Name: "Docker", Key: "docker", CPU: 1.1, RSS: 640_000_000, Threads: 42, ReadBps: 120_000, WriteBps: 80_000},
	}
	parts := []metrics.PartitionUsage{
		{Device: "/dev/nvme0n1p2", Mountpoint: "/", Fstype: "ext4", Total: 512_000_000_000, Used: 301_000_000_000, Free: 211_000_000_000, UsedPercent: 58.8},
		{Device: "/dev/nvme0n1p1", Mountpoint: "/boot/efi", Fstype: "vfat", Total: 536_870_912, Used: 62_000_000, Free: 474_870_912, UsedPercent: 11.5},
		{Device: "/dev/sda1", Mountpoint: "/mnt/data", Fstype: "ext4", Total: 2_000_000_000_000, Used: 1_600_000_000_000, Free: 400_000_000_000, UsedPercent: 80},
	}
	return metrics.Snapshot{
		Time: time.Now(),
		CPU: metrics.CPUStats{
			Total: 23, User: 14.8, System: 8.2, Idle: 77,
			Cores: []float64{24, 8, 51, 12, 4, 66, 31, 18, 44, 9, 22, 72, 13, 38, 5, 61, 27, 49, 16, 35},
			Load1: 1.22, Load5: 1.05, Load15: 0.98,
			Threads: 2184, Procs: 312, NumCores: 20,
		},
		Memory: metrics.MemStats{
			Total: 16_000_000_000, Used: 8_100_000_000, Available: 7_900_000_000,
			Cached: 4_200_000_000, Buffers: 380_000_000, Free: 3_100_000_000, UsedPercent: 50.6,
			SwapTotal: 8_000_000_000, SwapUsed: 1_400_000_000, SwapFree: 6_600_000_000, SwapUsedPercent: 17.5,
		},
		Disk:    metrics.DiskStats{ReadBps: 12 * 1024 * 1024, WriteBps: 3 * 1024 * 1024, Partitions: parts},
		Apps:    apps,
		Procs:   312,
		Threads: 2184,
	}
}
