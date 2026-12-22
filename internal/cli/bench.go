package cli

// @spec-link [[req_headless_tools]]
// @spec-link [[req_performance_budget]]

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// @spec-link [[module_cli_commands]]
var benchCommand = command{
	name:    "bench",
	usage:   "<scenario.yaml> [--days <n>] [--hardware <dir>]",
	summary: "measure the cost per tick of a scenario's idle run",
	run:     runBench,
}

// runBench plays the scenario's idle run twice, headless and at full speed
// (MS §17.4): once bare, for the overall cost per tick and the ticks per
// second, and once timed through the layer hook, for the cost of each
// layer. The hook reads the clock twice per layer, so the bare run alone
// gives the overall figure.
// @spec-link [[module_cli_commands]]
// @spec-link [[specification_hardware_directory]]
func runBench(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	days := fs.Int("days", 0, "run only the first `n` days, at least 1 (default: the whole scenario)")
	dir := fs.String("hardware", "hardware", "the hardware catalogue directory")
	pos, err := parseBenchArgs(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if len(pos) != 1 {
		fs.Usage()
		return exitUsage
	}
	daysSet := false
	fs.Visit(func(f *flag.Flag) { daysSet = daysSet || f.Name == "days" })
	if daysSet && *days < 1 {
		fmt.Fprintf(e.stderr, "archgm bench: --days must be at least 1, not %d\n", *days)
		return exitUsage
	}

	set := registries()
	cat, ok := scenarioCatalogue(c, set, *dir, e)
	if !ok {
		return exitUsage
	}
	s, err := scenario.LoadFile(set, cat, pos[0])
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm bench: %s: %v\n", pos[0], err)
		var findings scenario.Findings
		if errors.As(err, &findings) {
			return exitRejected
		}
		return exitUsage
	}

	bare, err := sim.New(s, set, sim.Options{})
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm bench: %s: %v\n", pos[0], err)
		return exitRejected
	}
	n := benchTicks(int64(*days), bare.EndTick())

	start := time.Now()
	stop, err := bare.Step(n, false)
	elapsed := time.Since(start)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm bench: tick %d: %v\n", bare.Tick(), err)
		return exitRejected
	}

	lt := &layerTimer{}
	timed, err := sim.New(s, set, sim.Options{LayerHook: lt.hook})
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm bench: %s: %v\n", pos[0], err)
		return exitRejected
	}
	start = time.Now()
	if _, err := timed.Step(stop.Ticks, false); err != nil {
		fmt.Fprintf(e.stderr, "archgm bench: tick %d: %v\n", timed.Tick(), err)
		return exitRejected
	}
	timedElapsed := time.Since(start)

	r := benchReport{
		scenario: s.ID, ticks: stop.Ticks, endTick: bare.EndTick(),
		from: s.Start, to: bare.Now(),
		elapsed: elapsed, timedElapsed: timedElapsed, layers: lt, empty: emptyLayer(),
	}
	r.write(e.stdout)
	return exitOK
}

// benchTicks is the number of ticks a bench of days days runs in a game
// that ends at tick end; 0 days is the whole game.
func benchTicks(days, end int64) int64 {
	if days > 0 && days*calendar.SecondsPerDay < end {
		return days * calendar.SecondsPerDay
	}
	return end
}

// parseBenchArgs parses args with fs, flags and arguments in any order, and
// returns the arguments.
func parseBenchArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return pos, nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

// layerTimer is the layer hook of the timed run: the time spent in each
// layer and its number of calls, indexed by the layer. Layers do not nest.
type layerTimer struct {
	begun time.Time
	ns    []time.Duration
	calls []int64
}

func (t *layerTimer) hook(l sim.Layer, begin bool) {
	if begin {
		t.begun = time.Now()
		return
	}
	d := time.Since(t.begun)
	for int(l) >= len(t.ns) {
		t.ns = append(t.ns, 0)
		t.calls = append(t.calls, 0)
	}
	t.ns[l] += d
	t.calls[l]++
}

// emptyLayer is what the hook measures for a layer that does nothing: the
// clock reading each layer's figure includes.
func emptyLayer() float64 {
	const n = 1 << 20
	t := &layerTimer{}
	for range n {
		t.hook(sim.LayerQueue, true)
		t.hook(sim.LayerQueue, false)
	}
	return float64(t.ns[sim.LayerQueue].Nanoseconds()) / n
}

type benchReport struct {
	scenario       string
	ticks, endTick int64
	from, to       time.Time

	elapsed      time.Duration // the bare run
	timedElapsed time.Duration // the timed run
	layers       *layerTimer
	empty        float64 // ns the hook measures for an empty layer
}

func (r benchReport) write(w io.Writer) {
	perTick := func(d time.Duration) float64 { return float64(d.Nanoseconds()) / float64(r.ticks) }
	const day = "2006-01-02 15:04 MST"

	fmt.Fprintf(w, "scenario  %s, %d ticks of %d (%s to %s)\n",
		r.scenario, r.ticks, r.endTick, r.from.UTC().Format(day), r.to.UTC().Format(day))
	fmt.Fprintf(w, "machine   %s, %d threads, host %s\n", processor(), runtime.NumCPU(), hostname())
	fmt.Fprintf(w, "go        %s %s/%s GOAMD64=%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, goamd64())
	fmt.Fprintf(w, "date      %s\n", time.Now().UTC().Format(day))
	fmt.Fprintln(w)
	if r.ticks == 0 {
		fmt.Fprintln(w, "overall   no tick run")
		return
	}
	fmt.Fprintf(w, "overall   %.1f ns/tick, %.0f ticks/s, %.3f s\n",
		perTick(r.elapsed), float64(r.ticks)/r.elapsed.Seconds(), r.elapsed.Seconds())
	fmt.Fprintln(w)
	fmt.Fprintf(w, "per layer, timed through the layer hook in a second run (an empty layer measures %.1f ns/call):\n", r.empty)
	fmt.Fprintf(w, "  %-14s %12s %12s %10s\n", "layer", "calls", "ns/call", "ns/tick")
	var inLayers time.Duration
	for i, d := range r.layers.ns {
		calls := r.layers.calls[i]
		if calls == 0 {
			continue
		}
		inLayers += d
		fmt.Fprintf(w, "  %-14s %12d %12.1f %10.1f\n",
			sim.Layer(i), calls, float64(d.Nanoseconds())/float64(calls), perTick(d))
	}
	fmt.Fprintf(w, "  %-14s %12s %12s %10.1f\n", "outside", "", "", perTick(r.timedElapsed-inLayers))
	fmt.Fprintf(w, "  %-14s %12s %12s %10.1f\n", "total", "", "", perTick(r.timedElapsed))
}

// processor is the first model name /proc/cpuinfo gives, or the
// architecture when it gives none.
func processor() string {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return runtime.GOARCH
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), ":")
		if ok && strings.TrimSpace(k) == "model name" {
			return strings.TrimSpace(v)
		}
	}
	return runtime.GOARCH
}

func hostname() string {
	h, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return h
}

// goamd64 is the GOAMD64 level the binary was built at.
func goamd64() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "GOAMD64" {
				return s.Value
			}
		}
	}
	return "unknown"
}
