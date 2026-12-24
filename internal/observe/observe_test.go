package observe

import (
	"context"
	"fmt"
	p "github.com/AlexItDev91/pulsar/internal/protocol"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHostCounters(t *testing.T) {
	a := parseCPU("cpu 10 0 20 70 0 0 0 0 4 0\ncpu0 0")
	b := parseCPU("cpu 20 0 30 90 0 0 0 0 8 0")
	if cpuLoad(a, b) != p.Value(50) || cpuLoad(b, a).State != p.Unknown {
		t.Fatal(a, b)
	}
	m := parseMemory("MemTotal: 1024 kB\nMemAvailable: 256 kB\n")
	if m.Memory.N != 768*1024 || m.Capacity.N != 1024*1024 {
		t.Fatal(m)
	}
	if parseMemory("MemTotal: 5 kB").Memory.State != p.Unknown {
		t.Fatal("missing memory")
	}
	if rate(10, 30, 2*time.Second) != p.Value(10) || rate(21, 4, time.Second).State != p.Unknown {
		t.Fatal("counter delta")
	}
}
func TestDockerSnapshots(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version":
			fmt.Fprint(w, `{"ApiVersion":"1.45"}`)
		case "/v1.45/containers/json":
			fmt.Fprint(w, `[{"Id":"abc123","Names":["/worker"],"Labels":{"com.docker.compose.project":"office","pulsar.environment":"staging"},"State":"running"},{"Id":"dead1","Names":["/old"],"Labels":{"pulsar.environment":"unsafe text"},"State":"exited"}]`)
		case "/v1.45/containers/abc123/stats":
			if r.URL.Query().Get("one-shot") != "true" {
				t.Error("blocking stats")
			}
			fmt.Fprint(w, `{"memory_stats":{"usage":123,"limit":500},"networks":{"eth0":{"rx_bytes":20,"tx_bytes":2}},"cpu_stats":{"cpu_usage":{"total_usage":1500000000}}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	d := &Docker{client: server.Client(), base: server.URL}
	f := p.New("node", "boot", 1)
	d.Sample(context.Background(), &f)
	if f.Docker != p.OK || len(f.Items) != 2 {
		t.Fatal(f)
	}
	if f.Items[0].Environment != "staging" || f.Items[1].Environment != "" {
		t.Fatal("unexpected application metadata", f.Items)
	}
	var seen bool
	for _, i := range f.Items {
		if i.Running {
			seen = i.Project == "office" && i.Name == "worker" && i.Metrics.Memory.N == 123 && i.Metrics.RX.State == p.Unknown
		}
	}
	if !seen {
		t.Fatal(f.Items)
	}
	f2 := p.New("node", "boot", 2)
	d.Sample(context.Background(), &f2)
	for _, i := range f2.Items {
		if i.Running && i.Metrics.RX != p.Value(0) {
			t.Fatal(i)
		}
	}
	server.Close()
	f3 := p.New("node", "boot", 3)
	d.Sample(context.Background(), &f3)
	if f3.Docker != p.Unknown || len(f3.Items) > 0 {
		t.Fatal("stale inventory")
	}
}

func TestDockerCPUZeroAndMissingSamples(t *testing.T) {
	samples := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version":
			fmt.Fprint(w, `{"ApiVersion":"1.45"}`)
		case "/v1.45/containers/json":
			fmt.Fprint(w, `[{"Id":"idle","State":"running"}]`)
		case "/v1.45/containers/idle/stats":
			fmt.Fprintf(w, `{"cpu_stats":{"cpu_usage":{"total_usage":%s}}}`, <-samples)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	d := &Docker{client: server.Client(), base: server.URL}
	for i, s := range []struct {
		counter  string
		state    p.State
		positive bool
	}{
		{"0", p.Unknown, false},
		{"0", p.OK, false},
		{"100", p.OK, true},
		{"null", p.Unknown, false},
		{"200", p.Unknown, false},
		{"0", p.Unknown, false},
		{"0", p.OK, false},
	} {
		samples <- s.counter
		f := p.New("node", "boot", uint64(i+1))
		d.Sample(context.Background(), &f)
		got := f.Items[0].Metrics.CPU
		if got.State != s.state || (got.N > 0) != s.positive {
			t.Errorf("sample %d (%s): got %+v, want state %q, positive=%v", i, s.counter, got, s.state, s.positive)
		}
	}
}

func TestDockerBlockOperationCase(t *testing.T) {
	for _, ops := range []struct{ read, write string }{
		{"Read", "Write"}, {"read", "write"}, {"READ", "WRITE"},
	} {
		t.Run(ops.read, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprintf(w, `{"blkio_stats":{"io_service_bytes_recursive":[{"op":%q,"value":1024},{"op":%q,"value":4096}]}}`, ops.read, ops.write)
			}))
			defer server.Close()
			item := p.Item{ID: "worker"}
			prev := counters{block: true, at: time.Now().Add(-time.Second)}
			d := Docker{client: server.Client(), base: server.URL, prev: map[string]counters{item.ID: prev}}
			d.stats(context.Background(), &item)
			read, write := item.Metrics.Read, item.Metrics.Write
			if read.State != p.OK || write.State != p.OK || read.N <= 0 || write.N != 4*read.N {
				t.Fatalf("unexpected block rates: read=%+v write=%+v", read, write)
			}
		})
	}
}
