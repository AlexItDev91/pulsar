// Package protocol defines the bounded newline-delimited snapshot stream.
package protocol

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"math"
	"regexp"
	"time"
)

const (
	Version  = 1
	MaxFrame = 1 << 20
	MaxItems = 512
	FreshFor = 10 * time.Second
)

type State string

const (
	Unknown     State = ""
	OK          State = "ok"
	Disabled    State = "disabled"
	Unsupported State = "unsupported"
)

type Metric struct {
	State State
	N     float64
}

func Value(n float64) Metric { return Metric{OK, n} }
func Missing(s State) Metric { return Metric{State: s} }

// CPU is a percentage (one core = 100% for containers). Sizes are bytes
// and transfer rates are bytes per second.
type Metrics struct {
	CPU, Memory, Capacity, Disk, DiskTotal, Read, Write, RX, TX Metric
}
type Item struct {
	ID, Project, Name string
	Environment       string `json:",omitempty"`
	Running           bool
	Metrics           Metrics
}
type Frame struct {
	Version          int
	Name, Generation string
	Seq              uint64
	At               time.Time
	Host             Metrics
	Items            []Item
	Docker           State
	Live             []Process      `json:",omitempty"`
	Processes        *ProcessSample `json:",omitempty"`
	Recent           ProcessHistory `json:",omitempty"`
}

func New(name, generation string, seq uint64) Frame {
	return Frame{Version: Version, Name: name, Generation: generation, Seq: seq, At: time.Now().UTC()}
}
func (f Frame) Stale(now time.Time) bool { return now.Sub(f.At) > FreshFor || f.At.Sub(now) > FreshFor }

var label = regexp.MustCompile("^[A-Za-z0-9_.-]{1,128}$")

func ValidLabel(s string) bool { return label.MatchString(s) }
func (m Metrics) valid() bool {
	for _, v := range []Metric{m.CPU, m.Memory, m.Capacity, m.Disk, m.DiskTotal, m.Read, m.Write, m.RX, m.TX} {
		switch v.State {
		case OK:
			if v.N < 0 || math.IsNaN(v.N) || math.IsInf(v.N, 0) {
				return false
			}
		case Unknown, Disabled, Unsupported:
			if v.N != 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

var ErrFrame = errors.New("invalid or incompatible snapshot")

func (f Frame) Validate() error {
	if f.Version != Version || f.Seq == 0 || f.At.IsZero() || !ValidLabel(f.Name) || !ValidLabel(f.Generation) || len(f.Items) > MaxItems || !f.Host.valid() || !f.validProcesses() {
		return ErrFrame
	}
	switch f.Docker {
	case OK, Unknown, Disabled, Unsupported:
	default:
		return ErrFrame
	}
	seen := make(map[string]bool, len(f.Items))
	for _, i := range f.Items {
		if seen[i.ID] || !ValidLabel(i.ID) || !ValidLabel(i.Name) || !ValidLabel(i.Project) || (i.Environment != "" && !ValidLabel(i.Environment)) || !i.Metrics.valid() {
			return ErrFrame
		}
		seen[i.ID] = true
	}
	return nil
}

type Reader struct {
	scanner          *bufio.Scanner
	name, generation string
	last             uint64
}

func NewReader(in io.Reader) *Reader {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 4096), MaxFrame)
	return &Reader{scanner: sc}
}
func (r *Reader) Next() (Frame, error) {
	if !r.scanner.Scan() {
		if e := r.scanner.Err(); e != nil {
			return Frame{}, e
		}
		return Frame{}, io.EOF
	}
	var f Frame
	if json.Unmarshal(r.scanner.Bytes(), &f) != nil || f.Validate() != nil {
		return Frame{}, ErrFrame
	}
	if r.last != 0 && (f.Name != r.name || f.Generation != r.generation || f.Seq <= r.last) {
		return Frame{}, ErrFrame
	}
	r.last, r.name, r.generation = f.Seq, f.Name, f.Generation
	return f, nil
}
