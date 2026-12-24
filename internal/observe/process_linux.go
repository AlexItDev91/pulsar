package observe

import (
	"os"
	"strconv"
	"strings"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"golang.org/x/sys/unix"
)

func uptimeTicks() uint64 {
	const atClktck = 17
	aux, _ := unix.Auxv()
	for _, pair := range aux {
		if pair[0] == atClktck {
			first, _, _ := strings.Cut(read("/proc/uptime"), " ")
			seconds, _ := strconv.ParseFloat(first, 64)
			return uint64(seconds * float64(pair[1]))
		}
	}
	return 0
}

func (t *Processes) Sample(f *p.Frame) {
	dir, e := os.Open("/proc")
	if e != nil {
		return
	}
	names, e := dir.Readdirnames(-1)
	dir.Close()
	if e != nil {
		return
	}
	now := uptimeTicks()
	total := parseCPU(read("/proc/stat")).total
	page := uint64(os.Getpagesize())
	list := make([]processStat, 0, len(names))
	partial := false
	self := os.Getpid()
	for _, n := range names {
		if n[0] < '0' || n[0] > '9' {
			continue
		}
		data, e := os.ReadFile("/proc/" + n + "/stat")
		if e != nil {
			if os.IsPermission(e) {
				partial = true
			}
			continue
		}
		if v, ok := parseProcess(string(data), page); ok {
			v.self = v.pid == self
			list = append(list, v)
		}
	}
	if len(list) == 0 {
		return
	}
	s, live := t.rank(list, total, now)
	s.At, s.HostCPU, s.Partial = f.At, f.Host.CPU, partial || s.Partial
	f.Live = live
	f.Processes = &s
}
