package observe

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	p "github.com/AlexItDev91/pulsar/internal/protocol"
)

type Docker struct {
	client        *http.Client
	base, version string
	prev          map[string]counters
}

func NewDocker(socket string) *Docker {
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}, MaxConnsPerHost: 4, MaxIdleConnsPerHost: 4}
	return &Docker{client: &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, base: "http://docker"}
}

func (d *Docker) CloseIdleConnections() {
	d.client.CloseIdleConnections()
}

func (d *Docker) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.base+path, nil)
	if err != nil {
		return err
	}
	res, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("docker: HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(out)
}

type container struct {
	ID, State string
	Names     []string
	Labels    map[string]string
}

var apiVersion = regexp.MustCompile(`^1\.[0-9]+$`)

func (d *Docker) Sample(ctx context.Context, f *p.Frame) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if d.version == "" {
		var v struct{ ApiVersion string }
		if d.get(ctx, "/version", &v) != nil || !apiVersion.MatchString(v.ApiVersion) {
			return
		}
		d.version = "/v" + v.ApiVersion
	}
	var list []container
	if d.get(ctx, d.version+"/containers/json?all=1", &list) != nil || len(list) > p.MaxItems {
		d.prev = nil
		d.version = ""
		return
	}
	for _, v := range list {
		if !p.ValidLabel(v.ID) {
			return
		}
	}
	items := make([]p.Item, len(list))
	next := make([]counters, len(list))
	var group sync.WaitGroup
	// Bound simultaneous requests even when the daemon has many containers.
	for worker := 0; worker < min(4, len(list)); worker++ {
		group.Go(func() {
			for i := worker; i < len(list); i += 4 {
				v := list[i]
				item := p.Item{ID: v.ID, Project: v.Labels["com.docker.compose.project"], Name: v.ID, Running: v.State == "running"}
				if env := v.Labels["pulsar.environment"]; p.ValidLabel(env) {
					item.Environment = env
				}
				if !p.ValidLabel(item.Project) {
					item.Project = "standalone"
				}
				if len(v.Names) > 0 {
					if n := strings.TrimPrefix(v.Names[0], "/"); p.ValidLabel(n) {
						item.Name = n
					}
				}
				if item.Running {
					next[i] = d.stats(ctx, &item)
				}
				items[i] = item
			}
		})
	}
	group.Wait()
	d.prev = make(map[string]counters, len(list))
	for i, v := range items {
		d.prev[v.ID] = next[i]
	}
	f.Items = items
	f.Docker = p.OK
}

type stats struct {
	Memory struct{ Usage, Limit *uint64 } `json:"memory_stats"`
	CPU    struct {
		Usage struct {
			Total *uint64 `json:"total_usage"`
		} `json:"cpu_usage"`
	} `json:"cpu_stats"`
	Networks map[string]struct {
		RX uint64 `json:"rx_bytes"`
		TX uint64 `json:"tx_bytes"`
	}
	Block struct {
		Bytes []struct {
			Op    string
			Value uint64
		} `json:"io_service_bytes_recursive"`
	} `json:"blkio_stats"`
}

func (d *Docker) stats(ctx context.Context, item *p.Item) counters {
	var s stats
	if d.get(ctx, d.version+"/containers/"+item.ID+"/stats?stream=false&one-shot=true", &s) != nil {
		return counters{}
	}
	m := &item.Metrics
	if s.Memory.Usage != nil {
		m.Memory = p.Value(float64(*s.Memory.Usage))
	}
	if s.Memory.Limit != nil {
		m.Capacity = p.Value(float64(*s.Memory.Limit))
	}
	c := counters{at: time.Now(), network: len(s.Networks) > 0, block: s.Block.Bytes != nil}
	for _, n := range s.Networks {
		c.rx += n.RX
		c.tx += n.TX
	}
	for _, b := range s.Block.Bytes {
		switch {
		case strings.EqualFold(b.Op, "Read"):
			c.read += b.Value
		case strings.EqualFold(b.Op, "Write"):
			c.write += b.Value
		}
	}
	prev := d.prev[item.ID]
	c.apply(prev, m)
	if s.CPU.Usage.Total != nil {
		c.hasCPU = true
		c.nanos = *s.CPU.Usage.Total
		if !prev.at.IsZero() && prev.hasCPU {
			v := rate(prev.nanos, c.nanos, c.at.Sub(prev.at))
			v.N /= 1e7
			m.CPU = v
		}
	}
	return c
}
