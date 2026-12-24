package health

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const reminder = 30 * time.Minute

type Incident struct {
	Level    Level
	Sent     time.Time
	Pending  string
	Recovery string
}
type State struct {
	Last      Baseline
	Incidents map[string]Incident
}

func (s *State) Observe(now time.Time, f Facts, checks []Check) {
	if s.Incidents == nil {
		s.Incidents = make(map[string]Incident)
	}
	f.Previous = s.Last
	if f.Boot != "" {
		if f.Boot != s.Last.Boot || f.OOM != nil {
			s.Last = Baseline{f.Boot, f.OOM}
		}
	}
	for _, check := range checks {
		k := check.Key()
		i, active := s.Incidents[k]
		r := check.Evaluate(f, i.Level)
		if r.Level == Unknown || !active && r.Level == Normal {
			continue
		}
		if r.Level != Event && r.Level == i.Level && (i.Pending != "" || now.Sub(i.Sent) < reminder) {
			continue
		}
		line := fmt.Sprintf("%s · %s · %s", r.Level, r.Detail, now.UTC().Format(time.RFC3339))
		// Keep at most one outstanding alert and its recovery per resource.
		if r.Level == Event {
			i.Pending = r.Detail + " · " + now.UTC().Format(time.RFC3339)
		} else if r.Level == Normal {
			i.Recovery = line
		} else {
			i.Pending = line
			i.Recovery = ""
		}
		i.Level = r.Level
		s.Incidents[k] = i
	}
}

func (s State) Message(host string) string {
	var lines []string
	var keys []string
	for k := range s.Incidents {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		i := s.Incidents[k]
		if i.Pending != "" {
			lines = append(lines, i.Pending)
		}
		if i.Recovery != "" {
			lines = append(lines, i.Recovery)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Pulsar · " + host + "\n" + strings.Join(lines, "\n")
}

func (s State) Delivered(now time.Time) {
	for k, i := range s.Incidents {
		if i.Level == Normal || i.Level == Event {
			delete(s.Incidents, k)
			continue
		}
		if i.Pending != "" {
			i.Sent = now
			i.Pending = ""
			s.Incidents[k] = i
		}
	}
}
