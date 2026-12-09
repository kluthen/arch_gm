package httpapi_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/client"
	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/httpapi"
	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// The M4b budgets (MS §17.4).
const (
	m4bLatency = 50 * time.Millisecond
	m4bMemory  = 200 << 20
)

// m4bYear is few-days stretched to 366 days, without its events, as M3's
// synthetic year-long game; the memory is measured at m4bBound, a year
// after its start.
const (
	m4bStart = "2027-01-04T00:00:00Z"
	m4bEnd   = "2028-01-05T00:00:00Z"
	m4bBound = "2028-01-04T00:00:00Z"
)

// m4bPerSpeed is the requests timed at each speed.
const m4bPerSpeed = 60

// M4b (MS §17.4, at wave 7's gate): a player's request in a live game is
// applied or answered within 50 ms at any speed, through HTTP; a one-year
// game held by the server stays under 200 MB. A player server on loopback,
// on the real clock, with a data directory as archgm serve has, and the
// player client: at x1, x10, x100, x1000, x10,000 and max it times a mix
// of requests (state, notices, actions, alerts, an action, an alert rule
// set, deleted and acknowledged, the speed change), an action applied
// when its answer gives the tick it is stamped with; then it runs the game
// at max to a year of game time and reads the heap held, after a GC. The
// waits it sends block by design and are not timed. Run on the reference
// machine with ARCHGM_M4B=1; it logs an M4b block.
//
// @test-link [[req_performance_budget]]
// @test-link [[rule_slow_machine_never_catches_up]]
func TestM4bRequestLatencyAndMemory(t *testing.T) {
	if os.Getenv("ARCHGM_M4B") == "" {
		t.Skip("M4b runs on the reference machine: ARCHGM_M4B=1")
	}
	ctx := context.Background()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	root := m4bScenarios(t)
	var base runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&base)

	d, err := live.Open(live.Options{Set: set, Scenarios: root, Data: t.TempDir(),
		Logf: func(f string, a ...any) { t.Errorf(f, a...) }})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	public := ln.Addr().String()
	s := httpapi.New(httpapi.Config{Driver: d, Set: set, PublicAddr: public,
		Logf: func(f string, a ...any) { t.Errorf(f, a...) }})
	hs := s.HTTPServer(public)
	go func() { _ = hs.Serve(ln) }()
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = s.Shutdown(sctx, hs)
	})
	c, err := client.New("http://" + public)
	if err != nil {
		t.Fatal(err)
	}

	ref, err := c.Create(ctx, "few-days")
	m4bMust(t, err)
	id := ref.ID
	_, err = c.Join(ctx, id)
	m4bMust(t, err)
	// A rule that never fires: a firing alert would hold the speed at x1.
	_, err = c.AlertSet(ctx, id, "m4b-watch", "customers<0")
	m4bMust(t, err)

	type timing struct {
		speed    string
		lat      []time.Duration
		kinds    map[string]int // request kind, its count
		refusals map[string]int // refusal code, its count
		applied  int            // actions answered with their tick
		slowest  string         // the slowest request's kind
	}
	var results []*timing
	var all []time.Duration
	size := "vm-2" // the size the next resize asks for
	for _, speed := range []string{"1", "10", "100", "1000", "10000", live.Max} {
		r := &timing{speed: speed, kinds: map[string]int{}, refusals: map[string]int{}}
		var worst time.Duration
		timed := func(kind string, f func() error) {
			start := time.Now()
			err := f()
			el := time.Since(start)
			r.lat = append(r.lat, el)
			r.kinds[kind]++
			if el > worst {
				worst, r.slowest = el, kind
			}
			var se *session.Error
			switch {
			case err == nil:
			case errors.As(err, &se):
				r.refusals[se.Code]++
			default:
				t.Fatalf("x%s %s: %v", speed, kind, err)
			}
		}
		until := ""
		if speed == live.Max {
			until = m4bBound
		}
		timed("speed", func() error {
			st, err := c.Speed(ctx, id, speed, until)
			if err == nil && st.Speed.Target != speed {
				return fmt.Errorf("the speed is %s, not %s", st.Speed.Target, speed)
			}
			return err
		})
		var since int64
		for i := 0; len(r.lat) < m4bPerSpeed; i++ {
			switch i % 8 {
			case 0:
				timed("state", func() error {
					doc, err := c.State(ctx, id, view.Player)
					if err == nil {
						since = max(doc.Tick-3600, 0)
					}
					return err
				})
			case 1:
				timed("notices", func() error { _, err := c.Notices(ctx, id, since); return err })
			case 2:
				timed("actions", func() error { _, err := c.Actions(ctx, id); return err })
			case 3:
				// A resize of app, back and forth, or a restart of db: an
				// action applied when answered with the tick it is stamped
				// with; one still under way refuses the next.
				timed("act", func() error {
					var err error
					if i%16 == 3 {
						_, err = c.Act(ctx, id, "resize", "app",
							map[string]json.RawMessage{"size": json.RawMessage(`"` + size + `"`)})
						if err == nil {
							size = map[string]string{"vm-1": "vm-2", "vm-2": "vm-1"}[size]
						}
					} else {
						_, err = c.Act(ctx, id, "restart", "db", nil)
					}
					if err == nil {
						r.applied++
					}
					return err
				})
			case 4:
				timed("alert_set", func() error { _, err := c.AlertSet(ctx, id, "m4b-tmp", "customers<0"); return err })
			case 5:
				timed("alerts", func() error { _, err := c.Alerts(ctx, id); return err })
			case 6:
				timed("alert_ack", func() error { _, err := c.AlertAck(ctx, id, "m4b-watch"); return err })
			case 7:
				timed("alert_delete", func() error { _, err := c.AlertDelete(ctx, id, "m4b-tmp"); return err })
			}
			if i%20 == 19 {
				// A short wait, untimed: it blocks by design.
				if _, err := c.Wait(ctx, id, time.Second, nil); err != nil {
					t.Fatalf("x%s wait: %v", speed, err)
				}
			}
		}
		all = append(all, r.lat...)
		results = append(results, r)
	}

	// The year: max until a year after the start, then the heap held.
	year, err := time.Parse(time.RFC3339, m4bBound)
	m4bMust(t, err)
	start, err := time.Parse(time.RFC3339, m4bStart)
	m4bMust(t, err)
	yearTick := int64(year.Sub(start) / time.Second)
	runStart := time.Now()
	var w httpapi.WaitDocument
	for {
		w, err = c.Wait(ctx, id, 30*time.Second, nil)
		m4bMust(t, err)
		if w.Tick >= yearTick || w.Status != "running" {
			break
		}
		if w.Speed.Target != live.Max {
			t.Fatalf("the speed dropped to x%s at tick %d (%s)", w.Speed.Target, w.Tick, w.Reason)
		}
	}
	yearRun := time.Since(runStart)
	if w.Tick < yearTick {
		t.Fatalf("the game stopped at tick %d (%s, %s), before the year's %d", w.Tick, w.Status, w.Reason, yearTick)
	}
	runtime.GC()
	runtime.GC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	rss := m4bRSS()

	// The block.
	var b strings.Builder
	fmt.Fprintf(&b, "M4b: %s, %d CPUs, %s\n", m4bCPU(), runtime.NumCPU(), runtime.Version())
	fmt.Fprintf(&b, "M4b: request latency, send to response, through HTTP on loopback (budget %v):\n", m4bLatency)
	failed := false
	for _, r := range results {
		med, mx := m4bMedian(r.lat), slices.Max(r.lat)
		fmt.Fprintf(&b, "M4b:   x%-5s n=%d median %v max %v (slowest %s); actions applied %d; refusals %v\n",
			r.speed, len(r.lat), m4bMs(med), m4bMs(mx), r.slowest, r.applied, r.refusals)
		if mx > m4bLatency {
			failed = true
		}
	}
	fmt.Fprintf(&b, "M4b:   all    n=%d median %v max %v\n", len(all), m4bMs(m4bMedian(all)), m4bMs(slices.Max(all)))
	fmt.Fprintf(&b, "M4b: the year at max: to tick %d (%s) in %v\n", w.Tick, w.Time, yearRun.Round(time.Second))
	fmt.Fprintf(&b, "M4b: memory held after GC (budget on HeapInuse, %d MB): HeapInuse %.1f MB, Sys %.1f MB, HeapAlloc %.1f MB, RSS %s; before the server: HeapInuse %.1f MB\n",
		m4bMemory>>20, m4bMB(ms.HeapInuse), m4bMB(ms.Sys), m4bMB(ms.HeapAlloc), rss, m4bMB(base.HeapInuse))
	t.Log("\n" + b.String())
	if failed {
		t.Errorf("a request took over %v", m4bLatency)
	}
	if ms.HeapInuse > m4bMemory {
		t.Errorf("the heap held is %.1f MB, over %d MB", m4bMB(ms.HeapInuse), m4bMemory>>20)
	}
}

// m4bScenarios is a scenarios root holding the year-long few-days.
func m4bScenarios(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../testdata/scenarios/valid/few-days/scenario.yaml")
	m4bMust(t, err)
	text := string(data)
	at := strings.Index(text, "\nevents:\n")
	if at < 0 {
		t.Fatal("no events block")
	}
	text = text[:at] + "\nevents: []\n"
	old := `end:   "2027-01-07T00:00:00Z"`
	if strings.Count(text, old) != 1 || !strings.Contains(text, `start: "`+m4bStart+`"`) {
		t.Fatal("few-days's start or end moved")
	}
	text = strings.Replace(text, old, `end:   "`+m4bEnd+`"`, 1)
	root := t.TempDir()
	m4bMust(t, os.MkdirAll(filepath.Join(root, "few-days"), 0o755))
	m4bMust(t, os.WriteFile(filepath.Join(root, "few-days", "scenario.yaml"), []byte(text), 0o644))
	return root
}

func m4bMust(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func m4bMedian(d []time.Duration) time.Duration {
	s := slices.Clone(d)
	slices.Sort(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

func m4bMs(d time.Duration) string {
	return fmt.Sprintf("%.2fms", float64(d)/float64(time.Millisecond))
}

func m4bMB(n uint64) float64 { return float64(n) / (1 << 20) }

// m4bCPU is the processor's model name, from /proc/cpuinfo.
func m4bCPU() string {
	return m4bProcField("/proc/cpuinfo", "model name", "unknown CPU")
}

// m4bRSS is the process's resident set, from /proc/self/status.
func m4bRSS() string {
	return m4bProcField("/proc/self/status", "VmRSS", "unknown")
}

func m4bProcField(path, name, none string) string {
	f, err := os.Open(path)
	if err != nil {
		return none
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), ":")
		if ok && strings.TrimSpace(k) == name {
			return strings.TrimSpace(v)
		}
	}
	return none
}
