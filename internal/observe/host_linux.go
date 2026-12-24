package observe

import (
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"golang.org/x/sys/unix"
	"os"
	"strconv"
	"strings"
	"time"
)

type Host struct {
	last cpu
	prev counters
}

func read(path string) string { b, _ := os.ReadFile(path); return string(b) }
func (h *Host) Sample() p.Metrics {
	m := parseMemory(read("/proc/meminfo"))
	cur := parseCPU(read("/proc/stat"))
	m.CPU = cpuLoad(h.last, cur)
	h.last = cur
	var fs unix.Statfs_t
	if unix.Statfs("/", &fs) == nil && fs.Blocks >= fs.Bfree {
		m.DiskTotal = p.Value(float64(fs.Blocks) * float64(fs.Bsize))
		m.Disk = p.Value(float64(fs.Blocks-fs.Bfree) * float64(fs.Bsize))
	}
	c := counters{at: time.Now()}
	// Aggregate physical devices only. Exclude virtual bridges and partitions.
	for line := range strings.SplitSeq(read("/proc/net/dev"), "\n") {
		name, data, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		if _, err := os.Stat("/sys/class/net/" + strings.TrimSpace(name) + "/device"); err != nil {
			continue
		}
		f := strings.Fields(data)
		if len(f) < 16 {
			continue
		}
		rx, e1 := strconv.ParseUint(f[0], 10, 64)
		tx, e2 := strconv.ParseUint(f[8], 10, 64)
		if e1 == nil && e2 == nil {
			c.network = true
			c.rx += rx
			c.tx += tx
		}
	}
	for line := range strings.SplitSeq(read("/proc/diskstats"), "\n") {
		f := strings.Fields(line)
		if len(f) < 14 {
			continue
		}
		if _, err := os.Stat("/sys/block/" + f[2] + "/device"); err != nil {
			continue
		}
		r, e1 := strconv.ParseUint(f[5], 10, 64)
		w, e2 := strconv.ParseUint(f[9], 10, 64)
		if e1 == nil && e2 == nil {
			c.block = true
			c.read += 512 * r
			c.write += 512 * w
		}
	}
	c.apply(h.prev, &m)
	h.prev = c
	return m
}
