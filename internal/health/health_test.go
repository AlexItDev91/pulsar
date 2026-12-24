package health

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestCapacity(t *testing.T) {
	for _, check := range []Check{Disk{}, Inodes{}} {
		for _, tc := range []struct {
			free, total uint64
			prev, want  Level
		}{
			{0, 0, Critical, Unknown}, {101, 100, Normal, Unknown}, {0, 100, Normal, Critical}, {4, 100, Normal, Critical}, {5, 100, Normal, Warning}, {14, 100, Normal, Warning}, {15, 100, Normal, Normal}, {20, 100, Warning, Warning}, {21, 100, Critical, Normal}, {6, 100, Critical, Critical},
		} {
			f := Facts{}
			c := Capacity{tc.free, tc.total}
			if check.Key() == "disk" {
				f.Blocks = c
			} else {
				f.Files = c
			}
			if got := check.Evaluate(f, tc.prev); got.Level != tc.want {
				t.Fatal(check.Key(), tc, got)
			}
		}
	}
}
func TestIncident(t *testing.T) {
	now := time.Unix(100000, 0)
	var state State
	step := func(free, total uint64) string {
		state.Observe(now, Facts{Blocks: Capacity{free, total}}, []Check{Disk{}})
		return state.Message("demo")
	}
	if step(50, 100) != "" {
		t.Fatal("healthy alert")
	}
	if !strings.Contains(step(12, 100), "WARNING") {
		t.Fatal("warning missing")
	}
	state.Delivered(now)
	if step(12, 100) != "" || step(0, 0) != "" {
		t.Fatal("repeat or false recovery")
	}
	if !strings.Contains(step(1, 100), "CRITICAL") {
		t.Fatal("no escalation")
	}
	if step(70, 100) == "" {
		t.Fatal("lost undelivered incident")
	}
	state.Delivered(now)
	if step(70, 100) != "" {
		t.Fatal("duplicate resolution")
	}
	step(1, 100)
	state.Delivered(now)
	now = now.Add(30 * time.Minute)
	if !strings.Contains(step(1, 100), "CRITICAL") {
		t.Fatal("no reminder")
	}
	state.Delivered(now)
	if !strings.Contains(step(21, 100), "RESOLVED") {
		t.Fatal("no recovery")
	}
}

type transport func(*http.Request) (*http.Response, error)

func (fn transport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
func TestTelegram(t *testing.T) {
	bot := Telegram{Token: "123:secret", Chat: "-10012345"}
	for _, ok := range []bool{false, true} {
		client := bot.client()
		client.Transport = transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != "api.telegram.org" || r.URL.Scheme != "https" || r.FormValue("chat_id") != bot.Chat || r.FormValue("text") != "hello" {
				t.Fatal("bad request")
			}
			if !ok {
				return nil, errors.New(r.URL.String())
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
		})
		err := bot.send(context.Background(), client, "hello")
		if (err == nil) != ok || err != nil && strings.Contains(err.Error(), "secret") {
			t.Fatal("delivery or redaction failed")
		}
	}
}

func TestKernelEvents(t *testing.T) {
	var s State
	now := time.Now()
	observe := func(id string, vm string) string {
		f := Facts{Boot: id, OOM: OOMCount(vm)}
		s.Observe(now, f, []Check{Reboot{}, OOM{}})
		return s.Message("demo")
	}
	if observe("a", "oom_kill 4") != "" || observe("a", "") != "" {
		t.Fatal("baseline")
	}
	if !strings.Contains(observe("a", "oom_kill 5"), "OOM") {
		t.Fatal("missing OOM")
	}
	s.Delivered(now)
	if observe("a", "oom_kill 5") != "" {
		t.Fatal("duplicate")
	}
	if !strings.Contains(observe("b", "oom_kill 0"), "reboot") {
		t.Fatal("missing reboot")
	}
}
func TestPressure(t *testing.T) {
	for _, tc := range []struct {
		line string
		want Level
	}{
		{"some avg10=3", Unknown}, {"full avg10=50 avg60=0.00", Normal}, {"full avg60=10.10", Critical}, {"full avg60=NaN", Unknown},
	} {
		if got := (Memory{}).Evaluate(Facts{Stall: Pressure(tc.line)}, Normal); got.Level != tc.want {
			t.Fatal(tc, got)
		}
	}
}

func TestDeliveryFailures(t *testing.T) {
	bot := Telegram{Token: "123:secret", Chat: "-10012345"}
	for _, tc := range []struct {
		status int
		body   string
		delay  time.Duration
	}{
		{429, `{"ok":false,"parameters":{"retry_after":90}}`, 90 * time.Second},
		{403, `{"ok":false,"description":"123:secret"}`, 0},
		{200, `{"ok":false}`, 0},
		{502, "<html>", 0},
	} {
		client := bot.client()
		client.Transport = transport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})
		err := bot.send(context.Background(), client, "test")
		if err == nil || strings.Contains(err.Error(), bot.Token) {
			t.Fatal("unexpected success or disclosure")
		}
		var wait RetryAfter
		errors.As(err, &wait)
		if time.Duration(wait) != tc.delay {
			t.Fatal("incorrect retry delay")
		}
	}
}
func TestInvalidDestinations(t *testing.T) {
	for _, bot := range []Telegram{{"123:secret", ""}, {"123:secret", "@name\n"}, {"123:secret/other", "-10012345"}, {"", "@demo_channel"}} {
		if bot.Valid() {
			t.Fatal("accepted invalid Telegram settings")
		}
	}
}

func TestMemoryPressureHysteresis(t *testing.T) {
	var state State
	now := time.Unix(100000, 0)
	for _, tc := range []struct {
		line string
		want Level
	}{
		{"full avg60=9.99", Unknown},
		{"full avg60=10.00", Critical},
		{"full avg60=9.99", Unknown},
		{"full avg60=10.01", Unknown},
		{"", Unknown},
		{"full avg60=5.00", Unknown},
		{"full avg60=4.99", Normal},
		{"full avg60=5.00", Unknown},
		{"full avg60=10.00", Critical},
	} {
		state.Observe(now, Facts{Stall: Pressure(tc.line)}, []Check{Memory{}})
		msg := state.Message("demo")
		if tc.want == Unknown && msg != "" || tc.want != Unknown && !strings.Contains(msg, string(tc.want)) {
			t.Errorf("%q: expected notification %q, got %q", tc.line, tc.want, msg)
		}
		state.Delivered(now)
		now = now.Add(30 * time.Second)
	}
}
