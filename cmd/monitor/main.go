// Command monitor is a small macOS-style activity monitor for Ubuntu.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"

	"monitor/internal/metrics"
	"monitor/internal/store"
	"monitor/internal/tray"
	"monitor/internal/ui"
	uitheme "monitor/internal/ui/theme"
)

// version can be overridden at build time:
//
//	go build -ldflags "-X main.version=1.2.3" ./cmd/monitor
var version = "0.1.0"

func main() {
	for _, arg := range os.Args[1:] {
		if arg == "--version" || arg == "-v" {
			fmt.Println("Activity Monitor", version)
			return
		}
	}

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	app.SetMetadata(fyne.AppMetadata{
		ID:      "io.github.nhatvy.activitymonitor",
		Name:    "Activity Monitor",
		Version: version,
		Build:   1,
	})

	fyneApp := app.NewWithID("io.github.nhatvy.activitymonitor")
	fyneApp.Settings().SetTheme(uitheme.New())
	fyneApp.SetIcon(ui.AppIcon())

	interval := refreshInterval()

	history := store.NewHistory(historySamples(interval))
	collector := metrics.NewSystemCollector()
	window := ui.NewApp(fyneApp, history)

	monitor := tray.New(fyneApp, tray.Callbacks{
		Show: func() { fyne.Do(window.Show) },
		OpenApp: func(name string) {
			fyne.Do(func() { window.SelectApp(name) })
		},
		Quit: func() { fyne.Do(fyneApp.Quit) },
	})
	monitor.Start()

	if !monitor.Available() {
		// Without a tray there is no way to bring a hidden window back.
		window.Window().SetCloseIntercept(func() { fyneApp.Quit() })
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go metrics.NewSampler(collector, interval).Run(ctx, func(snap metrics.Snapshot) {
		history.Add(snap)
		window.Update(snap)
		monitor.Update(snap)
	})

	// Rebuild the widget tree when the system switches light/dark variant.
	fyneApp.Settings().AddListener(func(fyne.Settings) {
		fyne.Do(window.Rebuild)
	})

	// Keyboard shortcuts.
	canvas := window.Window().Canvas()
	canvas.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyF, Modifier: fyne.KeyModifierControl}, func(fyne.Shortcut) {
		window.FocusSearch()
	})
	canvas.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyQ, Modifier: fyne.KeyModifierControl}, func(fyne.Shortcut) {
		fyneApp.Quit()
	})

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		cancel()
		fyne.Do(fyneApp.Quit)
	}()

	window.Show()
	fyneApp.Run()
	cancel()
}

// refreshInterval lets the user trade freshness for CPU usage, e.g.
//
//	MONITOR_REFRESH=2s activity-monitor
func refreshInterval() time.Duration {
	const fallback = time.Second
	raw := strings.TrimSpace(os.Getenv("MONITOR_REFRESH"))
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 250*time.Millisecond || d > 10*time.Second {
		slog.Warn("ignoring invalid MONITOR_REFRESH", "value", raw, "expected", "250ms..10s")
		return fallback
	}
	return d
}

// historySamples keeps the charts spanning one minute regardless of the
// sampling interval (the legend always says "Last 60 s").
func historySamples(interval time.Duration) int {
	n := int((time.Minute + interval - 1) / interval)
	if n < 4 {
		n = 4
	}
	return n
}
