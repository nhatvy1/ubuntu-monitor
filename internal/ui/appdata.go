package ui

import (
	"sort"
	"strings"

	"monitor/internal/format"
	"monitor/internal/metrics"
	"monitor/internal/ui/widgets"
)

type appMode int

const (
	modeCPU appMode = iota
	modeMemory
	modeDisk
)

func appColumns(mode appMode) []widgets.Column {
	switch mode {
	case modeMemory:
		return []widgets.Column{
			{Title: "Application"},
			{Title: "Memory", Width: 108},
			{Title: "% CPU", Width: 80},
			{Title: "Threads", Width: 78},
		}
	case modeDisk:
		return []widgets.Column{
			{Title: "Application"},
			{Title: "Disk I/O", Width: 112},
			{Title: "Read", Width: 98},
			{Title: "Write", Width: 98},
		}
	default:
		return []widgets.Column{
			{Title: "Application"},
			{Title: "% CPU", Width: 82},
			{Title: "Memory", Width: 108},
			{Title: "Threads", Width: 78},
		}
	}
}

func appDefaultSort(mode appMode) (col int, asc bool) {
	switch mode {
	case modeMemory:
		return 1, false
	case modeDisk:
		return 1, false
	default:
		return 1, false
	}
}

func appCellFloat(mode appMode, a metrics.AppUsage, col int) float64 {
	switch mode {
	case modeMemory:
		switch col {
		case 1:
			return float64(a.RSS)
		case 2:
			return a.CPU
		case 3:
			return float64(a.Threads)
		}
	case modeDisk:
		switch col {
		case 1:
			return float64(a.ReadBps + a.WriteBps)
		case 2:
			return float64(a.ReadBps)
		case 3:
			return float64(a.WriteBps)
		}
	default:
		switch col {
		case 1:
			return a.CPU
		case 2:
			return float64(a.RSS)
		case 3:
			return float64(a.Threads)
		}
	}
	return 0
}

func appRows(mode appMode, apps []metrics.AppUsage) []widgets.TableRow {
	rows := make([]widgets.TableRow, 0, len(apps))
	for _, a := range apps {
		var values []string
		switch mode {
		case modeMemory:
			values = []string{
				format.Bytes(a.RSS),
				format.Percent(a.CPU),
				format.Count(int(a.Threads)),
			}
		case modeDisk:
			values = []string{
				format.Rate(float64(a.ReadBps + a.WriteBps)),
				format.Rate(float64(a.ReadBps)),
				format.Rate(float64(a.WriteBps)),
			}
		default:
			values = []string{
				format.Percent(a.CPU),
				format.Bytes(a.RSS),
				format.Count(int(a.Threads)),
			}
		}
		rows = append(rows, widgets.TableRow{Name: a.Name, IconPath: a.IconPath, Values: values})
	}
	return rows
}

// appList wires the shared application table behaviour (search, sort,
// selection) for one tab.
type appList struct {
	mode  appMode
	table *widgets.AppTable
	icons *widgets.IconCache

	apps    []metrics.AppUsage
	visible []metrics.AppUsage
	query   string

	sortCol int
	sortAsc bool

	selectedKey string
}

func newAppList(mode appMode, icons *widgets.IconCache) *appList {
	col, asc := appDefaultSort(mode)
	l := &appList{mode: mode, icons: icons, sortCol: col, sortAsc: asc}
	l.table = widgets.NewAppTable(icons, appColumns(mode), l.onSelect, l.onSort)
	l.table.SetSort(l.sortCol, l.sortAsc)
	return l
}

func (l *appList) onSelect(index int, _ widgets.TableRow) {
	if index < 0 || index >= len(l.visible) {
		return
	}
	l.selectedKey = l.visible[index].Key
}

func (l *appList) onSort(col int) {
	if col == l.sortCol {
		l.sortAsc = !l.sortAsc
	} else {
		l.sortCol = col
		l.sortAsc = col == 0
	}
	l.apply()
	l.table.SetSort(l.sortCol, l.sortAsc)
}

// SetQuery filters applications by name.
func (l *appList) SetQuery(q string) {
	l.query = strings.TrimSpace(q)
	l.apply()
}

// Update feeds new data into the table.
func (l *appList) Update(apps []metrics.AppUsage) {
	l.apps = apps
	l.apply()
}

// SelectApp highlights the named application (best match).
func (l *appList) SelectApp(name string) {
	needle := strings.ToLower(strings.TrimSpace(name))
	if needle == "" {
		return
	}
	best := ""
	for _, a := range l.apps {
		lower := strings.ToLower(a.Name)
		if lower == needle {
			best = a.Key
			break
		}
		if best == "" && strings.Contains(lower, needle) {
			best = a.Key
		}
	}
	if best == "" {
		return
	}
	l.selectedKey = best
	l.apply()
}

func (l *appList) apply() {
	query := strings.ToLower(l.query)
	visible := make([]metrics.AppUsage, 0, len(l.apps))
	for _, a := range l.apps {
		if query != "" && !strings.Contains(strings.ToLower(a.Name), query) {
			continue
		}
		visible = append(visible, a)
	}

	col, asc := l.sortCol, l.sortAsc
	sort.SliceStable(visible, func(i, j int) bool {
		ni := strings.ToLower(visible[i].Name)
		nj := strings.ToLower(visible[j].Name)
		cmp := 0
		if col == 0 {
			cmp = strings.Compare(ni, nj)
		} else {
			vi, vj := appCellFloat(l.mode, visible[i], col), appCellFloat(l.mode, visible[j], col)
			switch {
			case vi < vj:
				cmp = -1
			case vi > vj:
				cmp = 1
			default:
				cmp = strings.Compare(ni, nj)
			}
		}
		if asc {
			return cmp < 0
		}
		return cmp > 0
	})

	l.visible = visible
	l.table.SetRows(appRows(l.mode, visible))

	selected := -1
	for i, a := range visible {
		if a.Key == l.selectedKey {
			selected = i
			break
		}
	}
	l.table.SetSelected(selected)
}
