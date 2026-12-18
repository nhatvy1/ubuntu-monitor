package metrics

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeResolver map[string]DesktopEntry

func (f fakeResolver) Lookup(exe string) (DesktopEntry, bool) {
	e, ok := f[exe]
	return e, ok
}

func TestGrouperMergesApplicationChildren(t *testing.T) {
	resolver := fakeResolver{
		"firefox": {Path: "/usr/share/applications/firefox.desktop", Name: "Firefox", Icon: "/icons/firefox.png"},
		"code":    {Path: "/usr/share/applications/code.desktop", Name: "Visual Studio Code"},
	}
	g := NewGrouper(resolver)

	records := []ProcRecord{
		{PID: 10, PPID: 1, Name: "firefox", Exe: "/usr/lib/firefox/firefox", CPU: 10, RSS: 100, Threads: 4, ReadBytes: 1000, WriteBytes: 500},
		{PID: 11, PPID: 10, Name: "firefox", Exe: "/usr/lib/firefox/firefox", CPU: 5, RSS: 50, Threads: 2, ReadBytes: 200, WriteBytes: 100},
		{PID: 12, PPID: 11, Name: "Web Content", Exe: "/usr/lib/firefox/firefox-bin", CPU: 1, RSS: 25, Threads: 1, ReadBytes: 50, WriteBytes: 25},
		{PID: 20, PPID: 1, Name: "code", Exe: "/usr/share/code/code", CPU: 3, RSS: 200, Threads: 8},
		{PID: 21, PPID: 20, Name: "extension-host", Exe: "/usr/share/code/code-helper", CPU: 2, RSS: 40, Threads: 3},
		{PID: 30, PPID: 1, Name: "mystery", Exe: "/usr/bin/mystery", CPU: 0.5, RSS: 10, Threads: 1},
	}

	apps, summary := g.Group(records, time.Now())

	assert.Equal(t, GroupSummary{Procs: 6, Threads: 19}, summary)
	require.Len(t, apps, 3)

	byName := map[string]AppUsage{}
	for _, a := range apps {
		byName[a.Name] = a
	}

	firefox, ok := byName["Firefox"]
	require.True(t, ok)
	assert.Equal(t, 3, firefox.Processes)
	assert.InDelta(t, 16.0, firefox.CPU, 0.001)
	assert.Equal(t, uint64(175), firefox.RSS)
	assert.Equal(t, int32(7), firefox.Threads)
	assert.Len(t, firefox.PIDs, 3)
	assert.Equal(t, "/icons/firefox.png", firefox.IconPath)

	code, ok := byName["Visual Studio Code"]
	require.True(t, ok)
	assert.Equal(t, 2, code.Processes, "code-helper must be grouped under its parent app")
	assert.InDelta(t, 5.0, code.CPU, 0.001)

	mystery, ok := byName["Mystery"]
	require.True(t, ok, "unmatched executables fall back to their own name")
	assert.Equal(t, "exe:mystery", mystery.Key)
}

func TestGrouperComputesIORates(t *testing.T) {
	g := NewGrouper(fakeResolver{})
	start := time.Now()

	first := []ProcRecord{{PID: 1, Name: "app", Exe: "/usr/bin/app", ReadBytes: 1000, WriteBytes: 2000}}
	g.Group(first, start)

	second := []ProcRecord{{PID: 1, Name: "app", Exe: "/usr/bin/app", ReadBytes: 3000, WriteBytes: 2000}}
	apps, _ := g.Group(second, start.Add(2*time.Second))

	require.Len(t, apps, 1)
	assert.Equal(t, uint64(1000), apps[0].ReadBps)
	assert.Equal(t, uint64(0), apps[0].WriteBps)
}

func TestGrouperDoesNotAttributeToSessionRoots(t *testing.T) {
	resolver := fakeResolver{
		"gnome-shell": {Path: "/usr/share/applications/org.gnome.Shell.desktop", Name: "GNOME Shell"},
	}
	g := NewGrouper(resolver)
	records := []ProcRecord{
		{PID: 1, PPID: 0, Name: "systemd", Exe: "/usr/lib/systemd/systemd"},
		{PID: 2, PPID: 1, Name: "gnome-shell", Exe: "/usr/bin/gnome-shell"},
		{PID: 3, PPID: 2, Name: "helper", Exe: "/usr/bin/helper"},
	}
	apps, _ := g.Group(records, time.Now())

	byName := map[string]AppUsage{}
	for _, a := range apps {
		byName[a.Name] = a
	}
	require.Contains(t, byName, "Helper")
	assert.NotContains(t, byName["Helper"].Key, "org.gnome.Shell")
}

func TestGrouperSkipsKernelThreads(t *testing.T) {
	g := NewGrouper(fakeResolver{})
	records := []ProcRecord{{PID: 2, Name: "kthreadd", Exe: "", CPU: 1, Threads: 1}}
	apps, summary := g.Group(records, time.Now())
	assert.Empty(t, apps)
	assert.Equal(t, 1, summary.Procs)
}

func TestCPUDelta(t *testing.T) {
	prev := cpuTimes{user: 100, system: 50, idle: 850}
	cur := cpuTimes{user: 110, system: 55, idle: 935}

	split, ok := cpuDelta(cur, prev)
	require.True(t, ok)
	assert.InDelta(t, 10, split.user, 0.001)
	assert.InDelta(t, 5, split.system, 0.001)
	assert.InDelta(t, 85, split.idle, 0.001)
	assert.InDelta(t, 15, split.total, 0.001)

	// iowait counts as idle; nice counts as user.
	prev = cpuTimes{idle: 100, iowait: 10}
	cur = cpuTimes{idle: 100, iowait: 30, nice: 2}
	split, ok = cpuDelta(cur, prev)
	require.True(t, ok)
	assert.InDelta(t, float64(2)/float64(22)*100, split.user, 0.001)
	assert.InDelta(t, float64(20)/float64(22)*100, split.idle, 0.001)
}

func TestCPUDeltaRejectsInvalidSamples(t *testing.T) {
	same := cpuTimes{user: 5, system: 5, idle: 90}
	_, ok := cpuDelta(same, same)
	assert.False(t, ok, "identical samples must not divide by zero")

	_, ok = cpuDelta(cpuTimes{}, cpuTimes{user: 10, idle: 90})
	assert.False(t, ok, "counter resets must be ignored")
}

func TestByteRate(t *testing.T) {
	assert.Equal(t, 1000.0, byteRate(3000, 1000, 2))
	assert.Equal(t, 0.0, byteRate(500, 1000, 1), "counter reset")
	assert.Equal(t, 0.0, byteRate(2000, 1000, 0), "no elapsed time")
}

func TestParseDesktopFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo.desktop")
	content := `[Desktop Entry]
Type=Application
Name=Foo Viewer
Exec=env FOO=1 /usr/bin/foo --new-window %U
Icon=foo
NoDisplay=false

[Desktop Action new]
Name=New
Exec=/usr/bin/foo --new
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	entry, ok := parseDesktopFile(path)
	require.True(t, ok)
	assert.Equal(t, "Foo Viewer", entry.Name)
	assert.Equal(t, "foo", entry.Icon)
	assert.Equal(t, []string{"foo"}, execNames(entry.Exec))
}

func TestParseDesktopFileSkipsHidden(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hidden.desktop")
	content := "[Desktop Entry]\nType=Application\nName=Hidden\nExec=/usr/bin/hidden\nNoDisplay=true\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	_, ok := parseDesktopFile(path)
	assert.False(t, ok)
}

func TestExecNames(t *testing.T) {
	cases := []struct {
		exec string
		want []string
	}{
		{"/usr/bin/firefox %u", []string{"firefox"}},
		{"env FOO=bar GTK_THEME=dark /opt/app/app %F", []string{"app"}},
		{"snap run slack %U", []string{"snap", "slack"}},
		{"flatpak run org.mozilla.firefox", []string{"flatpak", "org.mozilla.firefox", "firefox"}},
		{"sh -c '/usr/bin/thing --flag'", []string{"thing"}},
		{"", nil},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, execNames(tc.exec), "exec %q", tc.exec)
	}
}

func TestLookupFuzzyMatchAndCache(t *testing.T) {
	idx := &DesktopIndex{
		entries: []DesktopEntry{
			{Path: "a", Name: "Chrome", Exec: "/usr/bin/google-chrome-stable"},
			{Path: "b", Name: "Code", Exec: "/usr/share/code/code"},
		},
		byExe:       map[string]int{"google-chrome-stable": 0, "google-chrome": 1, "code": 1},
		lookupCache: map[string]int{},
		entriesPath: map[string]struct{}{},
	}
	// Overwrite the fuzzy target so it is deterministic.
	idx.entries[1] = DesktopEntry{Path: "b", Name: "Code"}
	idx.byExe = map[string]int{"google-chrome-stable": 0, "code": 1}

	e, ok := idx.Lookup("chrome")
	require.True(t, ok)
	assert.Equal(t, "Chrome", e.Name)

	e, ok = idx.Lookup("code")
	require.True(t, ok)
	assert.Equal(t, "Code", e.Name)

	_, ok = idx.Lookup("definitely-not-installed")
	assert.False(t, ok)
}

func TestDesktopIndexLoadsRealSystemWithoutPanic(t *testing.T) {
	idx := LoadDesktopEntries()
	assert.GreaterOrEqual(t, idx.Len(), 0)
	for _, e := range idx.Entries() {
		assert.NotEmpty(t, e.Name)
	}
}
