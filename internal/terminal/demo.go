package terminal

import (
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"math"
)

var servers = []string{"eu-main", "eu-lab"}

func DemoFrame(server int, seq uint64) p.Frame {
	f := p.New(servers[server], "demo", seq)
	f.Docker = p.OK
	wave := func(i int) float64 {
		x := float64(seq) + float64(i*4+server)
		return 1 + .28*math.Sin(x*.4) + .19*math.Cos(x*1.24)
	}
	f.Host = p.Metrics{CPU: p.Value(43 * wave(0)), Memory: p.Value((5 + wave(1)*.4) * gib), Capacity: p.Value(8 * gib), Disk: p.Value(91 * gib), DiskTotal: p.Value(160 * gib), Read: p.Value(7 * mib * wave(2)), Write: p.Value(2 * mib * wave(3)), RX: p.Value(mib * wave(4)), TX: p.Value(mib * .34 * wave(5))}
	for j, project := range []string{"atlas", "beacon", "north", "orbit", "studio"} {
		if server == 1 && j > 1 {
			break
		}
		for k, name := range []string{"api", "db", "gateway", "worker"} {
			i := j*4 + k
			item := p.Item{ID: project + "-" + name, Project: project, Name: name, Running: i != 3}
			if item.Running {
				item.Metrics = p.Metrics{CPU: p.Value(float64(2+i%8) * wave(i)), Memory: p.Value(float64(100+20*i) * mib * wave(i+1)), Capacity: p.Value(gib), Read: p.Value(mib * wave(i+2)), Write: p.Value(.3 * mib * wave(i+3)), RX: p.Value(80000 * wave(i)), TX: p.Value(20000 * wave(i+1))}
			}
			f.Items = append(f.Items, item)
		}
	}
	worker := p.Process{PID: 302, Start: 1, Name: "worker", CPU: p.Value(f.Host.CPU.N * .6), RSS: 210 * mib}
	db := p.Process{PID: 107, Start: 1, Name: "database", CPU: p.Value(f.Host.CPU.N * .2), RSS: 650 * mib}
	self := p.Process{PID: 704, Start: 1, Name: p.CollectorName, CPU: p.Value(0), RSS: 9 * mib}
	f.Live = []p.Process{worker, db, self, {PID: 303, PPID: 302, Name: "idle-task", CPU: p.Value(0), RSS: 2 * mib}}
	f.Processes = &p.ProcessSample{At: f.At, Collector: &self, HostCPU: f.Host.CPU, CPU: []p.Process{worker, db}, RAM: []p.Process{db, worker}}
	return f
}

// AdvanceDemo generates the next sample for the current viewing session.
func (d *Dashboard) AdvanceDemo() {
	if d.Demo && !d.menu {
		d.Accept(DemoFrame(d.Server, d.frame.Seq+1))
	}
}
