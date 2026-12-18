package metrics

import (
	"sort"
	"strings"
	"time"
)

// GroupSummary aggregates counters across all processes.
type GroupSummary struct {
	Procs   int
	Threads int
}

// ioState is the previous I/O counter reading for one process.
type ioState struct {
	read, write uint64
}

// Grouper merges the processes of one application (Firefox spawns dozens of
// children) into a single AppUsage row.
type Grouper struct {
	resolver Resolver

	prev    map[int32]ioState
	lastRun time.Time
	primed  bool
}

// NewGrouper creates a grouper using the given desktop entry resolver.
func NewGrouper(resolver Resolver) *Grouper {
	return &Grouper{resolver: resolver, prev: map[int32]ioState{}}
}

// sessionRoots are processes we never use as an ancestor match; otherwise every
// app would be attributed to the desktop shell or to systemd.
var sessionRoots = map[string]bool{
	"systemd": true, "init": true, "gnome-shell": true,
	"gnome-session-binary": true, "gnome-session-b": true, "gnome-session-c": true,
	"gnome-session-ctl": true, "dbus-daemon": true, "dbus-broker": true,
	"xorg": true, "xwayland": true, "kthreadd": true, "sddm": true,
	"gdm": true, "gdm-session-worker": true, "gdm-wayland-session": true,
	"gnome-keyring-daemon": true, "at-spi-bus-launcher": true,
	"pulseaudio": true, "pipewire": true, "wireplumber": true,
	"snapd": true, "containerd": true, "dockerd": true,
}

// Group aggregates the given records and computes per-process I/O rates from
// the previous call.
func (g *Grouper) Group(records []ProcRecord, now time.Time) ([]AppUsage, GroupSummary) {
	elapsed := 0.0
	if g.primed {
		elapsed = now.Sub(g.lastRun).Seconds()
	}
	if elapsed < 0 || elapsed > 60 {
		elapsed = 0
	}

	byPID := make(map[int32]ProcRecord, len(records))
	for _, r := range records {
		byPID[r.PID] = r
	}

	type acc struct {
		app AppUsage
	}
	apps := map[string]*acc{}
	summary := GroupSummary{}
	newPrev := make(map[int32]ioState, len(records))

	for _, r := range records {
		summary.Procs++
		summary.Threads += int(r.Threads)
		newPrev[r.PID] = ioState{read: r.ReadBytes, write: r.WriteBytes}

		if strings.TrimSpace(r.Exe) == "" {
			// Kernel thread: no executable, not interesting in the app lists.
			continue
		}

		var readRate, writeRate uint64
		if prev, ok := g.prev[r.PID]; ok && elapsed > 0 {
			if r.ReadBytes >= prev.read {
				readRate = uint64(float64(r.ReadBytes-prev.read) / elapsed)
			}
			if r.WriteBytes >= prev.write {
				writeRate = uint64(float64(r.WriteBytes-prev.write) / elapsed)
			}
		}

		key, name, icon := g.resolve(r, byPID)
		a := apps[key]
		if a == nil {
			a = &acc{app: AppUsage{Key: key, Name: name, IconPath: icon}}
			apps[key] = a
		}
		if a.app.IconPath == "" {
			a.app.IconPath = icon
		}
		a.app.PIDs = append(a.app.PIDs, r.PID)
		a.app.CPU += r.CPU
		a.app.RSS += r.RSS
		a.app.ReadBps += readRate
		a.app.WriteBps += writeRate
		a.app.Threads += r.Threads
		a.app.Processes++
	}

	g.prev = newPrev
	g.lastRun = now
	g.primed = true

	out := make([]AppUsage, 0, len(apps))
	for _, a := range apps {
		out = append(out, a.app)
	}
	// Stable base ordering: heaviest CPU first, name as tie-breaker.
	sort.Slice(out, func(i, j int) bool {
		if out[i].CPU == out[j].CPU {
			return out[i].Name < out[j].Name
		}
		return out[i].CPU > out[j].CPU
	})
	return out, summary
}

// resolve returns the grouping key, friendly name and icon path of a process.
func (g *Grouper) resolve(rec ProcRecord, byPID map[int32]ProcRecord) (key, name, icon string) {
	base := normalizeExe(rec.Exe)
	if base != "" && g.resolver != nil {
		if e, ok := g.resolver.Lookup(base); ok {
			return e.Path, e.Name, e.Icon
		}
	}

	// Walk up the parent chain: helpers such as Chrome's crashpad handler or
	// VS Code extension hosts belong to their launcher application.
	pid := rec.PPID
	for depth := 0; depth < 6 && pid > 1; depth++ {
		parent, ok := byPID[pid]
		if !ok {
			break
		}
		pbase := normalizeExe(parent.Exe)
		pname := strings.ToLower(parent.Name)
		if sessionRoots[pname] || sessionRoots[trimVersion(pname)] {
			break
		}
		if g.resolver != nil && pbase != "" {
			if e, ok := g.resolver.Lookup(pbase); ok {
				return e.Path, e.Name, e.Icon
			}
		}
		if parent.PPID == pid {
			break
		}
		pid = parent.PPID
	}

	display := strings.TrimSpace(rec.Name)
	if display == "" {
		display = base
	}
	if display == "" {
		display = "Unknown"
	}
	display = strings.TrimSuffix(display, ".exe")
	display = prettify(display)
	if base == "" {
		base = strings.ToLower(display)
	}
	return "exe:" + base, display, ""
}

func trimVersion(name string) string {
	if i := strings.IndexByte(name, '-'); i > 0 {
		return name[:i]
	}
	return name
}

// prettify turns "firefox" or "gnome-shell" into "Firefox" / "Gnome Shell".
func prettify(s string) string {
	s = strings.ReplaceAll(s, "_", " ")
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = []rune(strings.ToUpper(string(r[0])))[0]
	return string(r)
}
