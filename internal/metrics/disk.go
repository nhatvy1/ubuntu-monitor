package metrics

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/disk"
)

type diskIO struct {
	read, write uint64
}

// realFilesystems is the allow-list of filesystems shown in the Volumes card.
var realFilesystems = map[string]bool{
	"ext2": true, "ext3": true, "ext4": true, "xfs": true, "btrfs": true,
	"zfs": true, "f2fs": true, "vfat": true, "ntfs": true, "ntfs3": true,
	"exfat": true, "fuseblk": true, "nfs": true, "nfs4": true,
	"cifs": true, "smb3": true, "iso9660": true, "udf": true,
}

func (c *SystemCollector) collectDisk(ctx context.Context, out *DiskStats, now time.Time) {
	c.collectDiskIO(ctx, out, now)
	c.collectPartitions(ctx, out)
}

func (c *SystemCollector) collectDiskIO(ctx context.Context, out *DiskStats, now time.Time) {
	counters, err := disk.IOCountersWithContext(ctx)
	if err != nil {
		return
	}
	var total diskIO
	for name, ctr := range counters {
		if skipIODevice(name) {
			continue
		}
		total.read += ctr.ReadBytes
		total.write += ctr.WriteBytes
	}

	if c.haveDiskPrev {
		elapsed := now.Sub(c.diskPrevTime).Seconds()
		out.ReadBps = byteRate(total.read, c.diskPrev.read, elapsed)
		out.WriteBps = byteRate(total.write, c.diskPrev.write, elapsed)
	}
	c.diskPrev = total
	c.diskPrevTime = now
	c.haveDiskPrev = true
}

// byteRate converts two cumulative counters into bytes per second. Counter
// resets (device hot-plug) and zero elapsed time yield 0 instead of a spike.
func byteRate(cur, prev uint64, elapsed float64) float64 {
	if elapsed <= 0 || cur < prev {
		return 0
	}
	return float64(cur-prev) / elapsed
}

func skipIODevice(name string) bool {
	for _, prefix := range []string{"loop", "ram", "zram", "dm-", "md", "sr", "fd"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func (c *SystemCollector) collectPartitions(ctx context.Context, out *DiskStats) {
	parts, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return
	}
	seen := map[string]bool{}
	var list []PartitionUsage
	for _, p := range parts {
		if !realFilesystems[strings.ToLower(p.Fstype)] {
			continue
		}
		if seen[p.Mountpoint] {
			continue
		}
		usage, err := disk.UsageWithContext(ctx, p.Mountpoint)
		if err != nil || usage == nil || usage.Total == 0 {
			continue
		}
		seen[p.Mountpoint] = true
		list = append(list, PartitionUsage{
			Device:      p.Device,
			Mountpoint:  p.Mountpoint,
			Fstype:      p.Fstype,
			Total:       usage.Total,
			Used:        usage.Used,
			Free:        usage.Free,
			UsedPercent: usage.UsedPercent,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Mountpoint == "/" {
			return true
		}
		if list[j].Mountpoint == "/" {
			return false
		}
		return list[i].Mountpoint < list[j].Mountpoint
	})
	out.Partitions = list
}
