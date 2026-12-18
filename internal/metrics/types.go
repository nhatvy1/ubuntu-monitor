// Package metrics contains all system data collection. It must never import
// Fyne so that it can be reused (tray, tests, future D-Bus exporter).
package metrics

import "time"

// Snapshot is one point-in-time reading of the machine.
type Snapshot struct {
	Time    time.Time
	CPU     CPUStats
	Memory  MemStats
	Disk    DiskStats
	Apps    []AppUsage
	Procs   int
	Threads int
}

// CPUStats holds the overall CPU reading plus per-core utilisation.
type CPUStats struct {
	Total    float64   `json:"total"`
	User     float64   `json:"user"`
	System   float64   `json:"system"`
	Idle     float64   `json:"idle"`
	Cores    []float64 `json:"cores"`
	Load1    float64   `json:"load1"`
	Load5    float64   `json:"load5"`
	Load15   float64   `json:"load15"`
	Threads  int       `json:"threads"`
	Procs    int       `json:"procs"`
	NumCores int       `json:"numCores"`
}

// MemStats holds physical memory and swap usage.
type MemStats struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Available   uint64  `json:"available"`
	Cached      uint64  `json:"cached"`
	Buffers     uint64  `json:"buffers"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"usedPercent"`

	SwapTotal       uint64  `json:"swapTotal"`
	SwapUsed        uint64  `json:"swapUsed"`
	SwapFree        uint64  `json:"swapFree"`
	SwapUsedPercent float64 `json:"swapUsedPercent"`
}

// DiskStats holds aggregate I/O throughput and per-mount usage.
type DiskStats struct {
	ReadBps    float64          `json:"readBps"`
	WriteBps   float64          `json:"writeBps"`
	Partitions []PartitionUsage `json:"partitions"`
}

// PartitionUsage is one mounted filesystem.
type PartitionUsage struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	Fstype      string  `json:"fstype"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Free        uint64  `json:"free"`
	UsedPercent float64 `json:"usedPercent"`
}

// AppUsage is the aggregated resource usage of every process belonging to one
// application (for example all 40 Firefox content processes).
type AppUsage struct {
	Name      string  `json:"name"`
	Key       string  `json:"key"`
	IconPath  string  `json:"iconPath"`
	PIDs      []int32 `json:"pids"`
	CPU       float64 `json:"cpu"` // percent of one core
	RSS       uint64  `json:"rss"` // bytes
	ReadBps   uint64  `json:"readBps"`
	WriteBps  uint64  `json:"writeBps"`
	Threads   int32   `json:"threads"`
	Processes int     `json:"processes"`
}

// ProcRecord is a flat, resolver-friendly view of one process. The collector
// fills it from gopsutil and the Grouper turns a slice of them into AppUsage.
type ProcRecord struct {
	PID        int32
	PPID       int32
	Name       string
	Exe        string
	CPU        float64
	RSS        uint64
	Threads    int32
	ReadBytes  uint64
	WriteBytes uint64
}
