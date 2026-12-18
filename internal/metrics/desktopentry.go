package metrics

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// DesktopEntry is one application launcher parsed from a .desktop file.
type DesktopEntry struct {
	Path string // unique key (desktop file path)
	Name string
	Icon string // resolved absolute icon file, empty when not found
	Exec string
}

// Resolver maps an executable basename to a desktop entry.
type Resolver interface {
	Lookup(exeBase string) (DesktopEntry, bool)
}

// DesktopIndex maps executables to application metadata.
type DesktopIndex struct {
	entries []DesktopEntry
	byExe   map[string]int

	mu          sync.RWMutex
	lookupCache map[string]int
	iconOnce    sync.Once
	iconFiles   map[string]string
	entriesPath map[string]struct{}
}

// LoadDesktopEntries parses the standard application directories.
// Unreadable files are ignored: an empty index is a valid result.
func LoadDesktopEntries() *DesktopIndex {
	idx := &DesktopIndex{
		byExe:       map[string]int{},
		lookupCache: map[string]int{},
		entriesPath: map[string]struct{}{},
	}

	dirs := desktopDirs()
	for _, dir := range dirs {
		matches, err := filepath.Glob(filepath.Join(dir, "*.desktop"))
		if err != nil {
			continue
		}
		for _, path := range matches {
			entry, ok := parseDesktopFile(path)
			if !ok {
				continue
			}
			if _, seen := idx.entriesPath[path]; seen {
				continue
			}
			idx.entriesPath[path] = struct{}{}
			entry.Path = path
			entry.Icon = idx.resolveIcon(entry.Icon)
			entryIndex := len(idx.entries)
			idx.entries = append(idx.entries, entry)

			for _, name := range execNames(entry.Exec) {
				if _, exists := idx.byExe[name]; !exists {
					idx.byExe[name] = entryIndex
				}
			}
		}
	}
	return idx
}

// Len returns the number of parsed entries.
func (d *DesktopIndex) Len() int { return len(d.entries) }

// Entries exposes the parsed entries (used by tests and diagnostics).
func (d *DesktopIndex) Entries() []DesktopEntry { return d.entries }

// Lookup resolves an executable basename to an entry.
func (d *DesktopIndex) Lookup(exeBase string) (DesktopEntry, bool) {
	base := normalizeExe(exeBase)
	if base == "" {
		return DesktopEntry{}, false
	}
	d.mu.RLock()
	if i, ok := d.lookupCache[base]; ok {
		d.mu.RUnlock()
		if i < 0 {
			return DesktopEntry{}, false
		}
		return d.entries[i], true
	}
	d.mu.RUnlock()

	found := -1
	if i, ok := d.byExe[base]; ok {
		found = i
	}
	if found < 0 {
		if i, ok := d.byExe[stripExeSuffix(base)]; ok {
			found = i
		}
	}
	if found < 0 && len(base) >= 4 {
		// Chrome-style mismatch: exe "chrome" vs Exec "google-chrome-stable".
		bestLen := 0
		for name, i := range d.byExe {
			if len(name) < 4 {
				continue
			}
			if strings.Contains(name, base) || strings.Contains(base, name) {
				if len(name) > bestLen {
					bestLen = len(name)
					found = i
				}
			}
		}
	}

	d.mu.Lock()
	d.lookupCache[base] = found
	d.mu.Unlock()

	if found < 0 {
		return DesktopEntry{}, false
	}
	return d.entries[found], true
}

func desktopDirs() []string {
	home, _ := os.UserHomeDir()
	dirs := []string{
		"/var/lib/snapd/desktop/applications",
		"/var/lib/flatpak/exports/share/applications",
	}
	if home != "" {
		dirs = append(dirs,
			filepath.Join(home, ".local/share/applications"),
			filepath.Join(home, ".local/share/flatpak/exports/share/applications"),
		)
	}
	dirs = append(dirs,
		"/usr/local/share/applications",
		"/usr/share/applications",
	)
	if xdg := os.Getenv("XDG_DATA_DIRS"); xdg != "" {
		for _, d := range strings.Split(xdg, ":") {
			if d == "" {
				continue
			}
			dirs = append(dirs, filepath.Join(d, "applications"))
		}
	}
	return dirs
}

func parseDesktopFile(path string) (DesktopEntry, bool) {
	f, err := os.Open(path)
	if err != nil {
		return DesktopEntry{}, false
	}
	defer f.Close()

	values := map[string]string{}
	inMain := false
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			inMain = line == "[Desktop Entry]"
			continue
		}
		if !inMain {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if strings.Contains(key, "[") { // localized variant, keep only the base key
			continue
		}
		values[key] = strings.TrimSpace(value)
	}

	if values["Type"] != "" && values["Type"] != "Application" {
		return DesktopEntry{}, false
	}
	if values["Hidden"] == "true" || values["NoDisplay"] == "true" {
		return DesktopEntry{}, false
	}
	name := values["Name"]
	if name == "" {
		return DesktopEntry{}, false
	}
	return DesktopEntry{
		Name: name,
		Icon: values["Icon"],
		Exec: values["Exec"],
	}, true
}

// execNames extracts candidate executable basenames from an Exec= line.
func execNames(exec string) []string {
	fields := splitCommand(exec)
	// Skip env/shell prefixes and environment assignments.
	for len(fields) > 0 {
		f := fields[0]
		switch {
		case f == "env":
			fields = fields[1:]
			continue
		case strings.Contains(f, "=") && !strings.Contains(f, "/"):
			fields = fields[1:]
			continue
		case f == "sh" || f == "/bin/sh" || f == "bash" || f == "/bin/bash":
			if len(fields) > 2 && fields[1] == "-c" {
				fields = splitCommand(fields[2])
			} else {
				return nil
			}
			continue
		}
		break
	}
	if len(fields) == 0 {
		return nil
	}

	first := fields[0]
	var names []string
	base := normalizeExe(first)
	if base != "" {
		names = append(names, base)
	}
	// snap run <name>
	if base == "snap" && len(fields) >= 3 && fields[1] == "run" {
		if n := normalizeExe(fields[2]); n != "" {
			names = append(names, n)
		}
	}
	// flatpak run <app.id>
	if base == "flatpak" && len(fields) >= 3 && fields[1] == "run" {
		id := strings.TrimSpace(fields[2])
		if n := normalizeExe(id); n != "" {
			names = append(names, n)
		}
		if i := strings.LastIndex(id, "."); i >= 0 && i+1 < len(id) {
			if n := normalizeExe(id[i+1:]); n != "" {
				names = append(names, n)
			}
		}
	}
	return dedupe(names)
}

func splitCommand(s string) []string {
	var out []string
	var cur strings.Builder
	quote := rune(0)
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
		case r == ' ' || r == '\t' || r == '\n':
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func normalizeExe(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "\"'")
	if s == "" || strings.HasPrefix(s, "%") || strings.HasPrefix(s, "$") {
		return ""
	}
	s = filepath.Base(s)
	return strings.ToLower(s)
}

func stripExeSuffix(base string) string {
	for _, suffix := range []string{"-stable", "-beta", "-unstable", "-canary", "-dev"} {
		if strings.HasSuffix(base, suffix) {
			return strings.TrimSuffix(base, suffix)
		}
	}
	return base
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := in[:0]
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// --- icon resolution -------------------------------------------------------

var iconRoots = func() []string {
	home, _ := os.UserHomeDir()
	roots := []string{
		"/usr/share/pixmaps",
		"/usr/share/icons",
		"/usr/local/share/icons",
		"/var/lib/snapd/desktop/icons",
		"/var/lib/flatpak/exports/share/icons",
	}
	if home != "" {
		roots = append(roots,
			filepath.Join(home, ".local/share/icons"),
			filepath.Join(home, ".local/share/flatpak/exports/share/icons"),
		)
	}
	return roots
}()

func (d *DesktopIndex) resolveIcon(icon string) string {
	icon = strings.TrimSpace(icon)
	if icon == "" {
		return ""
	}
	if strings.HasPrefix(icon, "/") {
		// Fyne decodes PNG/JPEG/SVG only; XPM and friends would log errors on
		// every repaint, so reject them up front.
		switch strings.ToLower(filepath.Ext(icon)) {
		case ".png", ".svg", ".jpg", ".jpeg":
		default:
			return ""
		}
		if st, err := os.Stat(icon); err == nil && !st.IsDir() {
			return icon
		}
		return ""
	}
	// Snap desktop files reference ${SNAP} which cannot be expanded here.
	if strings.Contains(icon, "$") {
		return ""
	}

	d.iconOnce.Do(func() { d.iconFiles = buildIconIndex() })

	name := strings.TrimSuffix(strings.TrimSuffix(icon, ".png"), ".svg")
	return d.iconFiles[name]
}

// buildIconIndex walks the icon theme roots once and keeps the highest
// resolution file for every icon name.
func buildIconIndex() map[string]string {
	files := map[string]string{}
	score := map[string]int{}
	for _, root := range iconRoots {
		_ = filepath.WalkDir(root, func(path string, e os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if e.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext != ".png" && ext != ".svg" {
				return nil
			}
			name := strings.TrimSuffix(filepath.Base(path), ext)
			s := iconScore(path, ext)
			if cur, ok := score[name]; !ok || s > cur {
				files[name] = path
				score[name] = s
			}
			return nil
		})
	}
	return files
}

func iconScore(path, ext string) int {
	s := 48
	parts := strings.Split(filepath.Dir(path), string(filepath.Separator))
	for _, p := range parts {
		if p == "scalable" {
			s = 100
			continue
		}
		if i := strings.IndexByte(p, 'x'); i > 0 {
			if n, err := strconv.Atoi(p[:i]); err == nil && n > s {
				s = n
			}
		}
	}
	if ext == ".png" {
		s += 2
	}
	return s
}
