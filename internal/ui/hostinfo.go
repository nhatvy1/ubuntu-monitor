package ui

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// hostInfo supplies the static machine description and live uptime shown in
// the footer strip (like "ubuntu-desktop · Ubuntu 24.04 LTS · Uptime 2d 14h 32m").
type hostInfo struct {
	hostname   string
	osName     string
	uptimeBase time.Duration
	started    time.Time
}

func readHostInfo() hostInfo {
	h := hostInfo{
		hostname: "linux",
		osName:   "Linux",
		started:  time.Now(),
	}
	if name, err := os.Hostname(); err == nil && strings.TrimSpace(name) != "" {
		h.hostname = strings.TrimSpace(name)
	}
	if f, err := os.Open("/etc/os-release"); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				v := strings.TrimPrefix(line, "PRETTY_NAME=")
				v = strings.Trim(v, `"'`)
				if v != "" {
					h.osName = v
				}
				break
			}
		}
	}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		fields := strings.Fields(string(b))
		if len(fields) > 0 {
			if sec, err := strconv.ParseFloat(fields[0], 64); err == nil && sec > 0 {
				h.uptimeBase = time.Duration(sec * float64(time.Second))
			}
		}
	}
	return h
}

// summary renders the left side of the footer, including live uptime.
func (h hostInfo) summary(now time.Time) string {
	up := h.uptimeBase
	if d := now.Sub(h.started); d > 0 {
		up += d
	}
	return fmt.Sprintf("%s · %s · Uptime %s", h.hostname, h.osName, formatUptime(up))
}

func formatUptime(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	totalMin := int(d / time.Minute)
	days := totalMin / (24 * 60)
	hours := (totalMin / 60) % 24
	mins := totalMin % 60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh %dm", days, hours, mins)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, mins)
	default:
		return fmt.Sprintf("%dm", mins)
	}
}
