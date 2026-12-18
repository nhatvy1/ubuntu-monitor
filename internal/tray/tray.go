// Package tray implements the system tray quick-view menu.
package tray

import (
	"fmt"
	"log/slog"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"monitor/internal/format"
	"monitor/internal/metrics"
	"monitor/internal/ui"
)

// Callbacks are invoked from the tray menu and quick-view panel.
type Callbacks struct {
	Show    func()
	OpenApp func(name string)
	Quit    func()
}

// Tray owns the status icon, the quick-view panel and the fallback menu.
type Tray struct {
	app   fyne.App
	desk  desktop.App
	cb    Callbacks
	quick *ui.QuickView

	available bool
	lastIcon  int
	lastSig   string
	lastMenu  time.Time
}

// New creates a tray controller. On platforms without a tray it becomes a no-op.
func New(a fyne.App, cb Callbacks) *Tray {
	t := &Tray{app: a, cb: cb, lastIcon: -1}
	if d, ok := a.(desktop.App); ok {
		t.desk = d
		t.available = true
		t.quick = ui.NewQuickView(a, ui.QuickViewCallbacks{
			OpenApp: cb.OpenApp,
			Open:    cb.Show,
			Quit:    cb.Quit,
		})
	} else {
		slog.Warn("system tray is not available on this platform")
	}
	return t
}

// Available reports whether a tray is supported.
func (t *Tray) Available() bool { return t.available }

// Start installs the initial icon, menu and quick-view window.
func (t *Tray) Start() {
	if !t.available {
		return
	}
	t.desk.SetSystemTrayIcon(ui.TrayIcon(0))
	t.desk.SetSystemTrayMenu(fyne.NewMenu("Activity Monitor",
		fyne.NewMenuItem("Collecting data…", nil),
	))
	if t.quick != nil {
		t.desk.SetSystemTrayWindow(t.quick.Window())
	}
}

// Update refreshes the gauge icon, the quick-view panel and, at most every two
// seconds, the fallback menu.
func (t *Tray) Update(snap metrics.Snapshot) {
	if !t.available {
		return
	}

	pct := int(math.Round(snap.CPU.Total))
	if pct != t.lastIcon {
		t.lastIcon = pct
		icon := ui.TrayIcon(snap.CPU.Total)
		fyne.Do(func() { t.desk.SetSystemTrayIcon(icon) })
	}

	if q := t.quick; q != nil {
		fyne.Do(func() { q.Update(snap) })
	}

	if time.Since(t.lastMenu) < 2*time.Second {
		return
	}
	sig := signature(snap)
	if sig == t.lastSig {
		return
	}
	t.lastSig = sig
	t.lastMenu = time.Now()

	menu := t.buildMenu(snap)
	fyne.Do(func() { t.desk.SetSystemTrayMenu(menu) })
}

// buildMenu keeps the native (right-click) menu short and scannable; the full
// quick view is the borderless panel shown from the tray icon.
func (t *Tray) buildMenu(snap metrics.Snapshot) *fyne.Menu {
	m := snap.Memory
	summary := fmt.Sprintf("CPU %s  ·  Memory %s / %s",
		format.Percent0(snap.CPU.Total), format.Bytes(m.Used), format.Bytes(m.Total))
	disk := fmt.Sprintf("Disk  R %s  ·  W %s",
		format.RateCompact(snap.Disk.ReadBps), format.RateCompact(snap.Disk.WriteBps))

	summaryItem := disabledItem(summary)
	diskItem := disabledItem(disk)
	items := []*fyne.MenuItem{summaryItem, diskItem, fyne.NewMenuItemSeparator()}

	open := fyne.NewMenuItem("Open Activity Monitor", func() {
		if t.cb.Show != nil {
			t.cb.Show()
		}
	})
	quit := fyne.NewMenuItem("Quit", func() {
		if t.cb.Quit != nil {
			t.cb.Quit()
		}
	})
	quit.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyQ, Modifier: fyne.KeyModifierControl}
	items = append(items, open, quit)

	return fyne.NewMenu("Activity Monitor", items...)
}

func disabledItem(label string) *fyne.MenuItem {
	item := fyne.NewMenuItem(label, nil)
	item.Disabled = true
	return item
}

// signature is a cheap fingerprint used to avoid rebuilding the native menu.
func signature(snap metrics.Snapshot) string {
	return fmt.Sprintf("c%.0f|m%.0f|r%.0f|w%.0f",
		snap.CPU.Total, float64(snap.Memory.Used)/(1024*1024),
		snap.Disk.ReadBps/(1024*1024), snap.Disk.WriteBps/(1024*1024))
}
