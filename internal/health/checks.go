package health

import "fmt"

type Level string

const (
	Unknown  Level = ""
	Normal   Level = "RESOLVED"
	Warning  Level = "WARNING"
	Critical Level = "CRITICAL"
)

type Capacity struct{ Free, Total uint64 }
type Baseline struct {
	Boot string
	OOM  *uint64
}
type Facts struct {
	Blocks, Files Capacity
	Boot          string
	OOM           *uint64
	Stall         *float64
	Previous      Baseline
}
type Result struct {
	Level  Level
	Detail string
}
type Check interface {
	Key() string
	Evaluate(Facts, Level) Result
}
type Disk struct{}

func (Disk) Key() string { return "disk" }
func (Disk) Evaluate(f Facts, last Level) Result {
	return capacity("/ available space", f.Blocks, last)
}

type Inodes struct{}

func (Inodes) Key() string                         { return "inodes" }
func (Inodes) Evaluate(f Facts, last Level) Result { return capacity("/ free inodes", f.Files, last) }

const (
	criticalFree  = 5
	warningFree   = 15
	recoveredFree = 20
)

func capacity(label string, c Capacity, last Level) Result {
	if c.Total == 0 || c.Free > c.Total {
		return Result{}
	}
	pct := 100 * float64(c.Free) / float64(c.Total)
	level := Normal
	switch {
	case pct < criticalFree:
		level = Critical
	case pct <= recoveredFree && (last == Critical || last == Warning):
		level = last
	case pct < warningFree:
		level = Warning
	}
	return Result{level, fmt.Sprintf("%s %.2f%%", label, pct)}
}
