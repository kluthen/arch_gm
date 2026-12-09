package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/client"
	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/view"
)

// fakeClock is a clock the test moves by hand (internal/live's tests
// have the same).
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
}

type fakeTimer struct {
	clk   *fakeClock
	at    time.Time
	c     chan time.Time
	fired bool
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) NewTimer(d time.Duration) live.Timer {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{clk: c, at: c.now.Add(d), c: make(chan time.Time, 1)}
	if d <= 0 {
		t.fired = true
		t.c <- c.now
		return t
	}
	c.timers = append(c.timers, t)
	return t
}

// Advance waits until the running game sleeps on the clock, having run
// its batch and served the requests that arrived meanwhile, then moves
// the clock by d and fires the timers then due.
func (c *fakeClock) Advance(t *testing.T, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		c.mu.Lock()
		if len(c.timers) > 0 {
			break
		}
		c.mu.Unlock()
		if time.Now().After(deadline) {
			t.Fatal("no game sleeps on the clock")
		}
		time.Sleep(50 * time.Microsecond)
	}
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	kept := c.timers[:0]
	for _, tm := range c.timers {
		if !tm.at.After(c.now) {
			tm.fired = true
			tm.c <- c.now
		} else {
			kept = append(kept, tm)
		}
	}
	c.timers = kept
}

func (t *fakeTimer) C() <-chan time.Time { return t.c }

func (t *fakeTimer) Stop() bool {
	t.clk.mu.Lock()
	defer t.clk.mu.Unlock()
	if t.fired {
		return false
	}
	t.clk.timers = slices.DeleteFunc(t.clk.timers, func(x *fakeTimer) bool { return x == t })
	return true
}

// twoDays is the two-day synthetic scenario of the end-to-end test: a
// night crash that fires a rule on app.cpu's gap.
const twoDays = "../../testdata/golden/alert-lifecycle/scenario.yaml"

// e2eCadence is the streams' game-time cadence.
const e2eCadence = "1h"

// A two-day synthetic scenario played through the player commands against
// a server on a test clock, its actions landing on ticks the clock sets,
// and stepped on the author path with the same action log, gives
// identical saves; the live stream opened with a game-time cadence
// carries the same messages as the NDJSON stream of that save at that
// cadence, apart from the speed messages and the frames' speed field
// (MS §21 items 8 and 12).
//
// @test-link [[req_player_cli]]
// @test-link [[req_engine_api]]
// @test-link [[api_player_client]]
// @test-link [[vision_arch_gm]]
func TestPlayerCommandsAndAuthorPathGiveTheSameGame(t *testing.T) {
	root := t.TempDir()
	text, err := os.ReadFile(twoDays)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "alert-lifecycle"), 0o755); err != nil {
		t.Fatal(err)
	}
	scenarioPath := filepath.Join(root, "alert-lifecycle", "scenario.yaml")
	if err := os.WriteFile(scenarioPath, text, 0o644); err != nil {
		t.Fatal(err)
	}
	clk := &fakeClock{now: time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC)}
	ts := newTestServer(t, root, true, clk)
	t.Setenv(ServerEnv, ts.base)
	t.Setenv(GameEnv, "")
	t.Setenv(PlayerOnlyEnv, "")

	id, _ := game(t, 0, "new", "alert-lifecycle")
	id = strings.TrimSpace(id)

	// The live stream, opened before the join: from tick 0 to the end.
	cl, err := client.New(ts.base)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cadence, _ := time.ParseDuration(e2eCadence)
	body, err := cl.Stream(ctx, id, view.Player, cadence)
	if err != nil {
		t.Fatal(err)
	}
	liveMsgs := make(chan []string, 1)
	go func() {
		defer func() { _ = body.Close() }()
		var data []string
		sc := bufio.NewScanner(body)
		sc.Buffer(make([]byte, 0, 1<<16), 1<<24)
		for sc.Scan() {
			if line, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
				data = append(data, line)
			}
		}
		liveMsgs <- data
	}()

	// The play: a few steps at x1 and x1000 on the test clock, then runs
	// at max to the alert, to a bound, and to the end.
	game(t, 0, "join")
	game(t, 0, "alert", "set", "few", "customers<5")
	clk.Advance(t, 5*time.Second)
	game(t, 0, "act", "resize", "app", "--param", "size=vm-2")
	clk.Advance(t, 3*time.Second)
	game(t, 0, "speed", "1000")
	clk.Advance(t, 2*time.Second)
	// app.cpu has data once the first minutes have run.
	game(t, 0, "alert", "set", "app-down", "app.cpu=nodata")
	clk.Advance(t, 1500*time.Millisecond)

	game(t, 0, "speed", "max")
	w := waitFor(t, "alert")
	for _, a := range w.Alerts {
		if a.State == "firing" {
			game(t, 0, "alert", "ack", a.Rule)
		}
	}
	clk.Advance(t, 2*time.Second)
	game(t, 0, "speed", "max", "--until", "2027-01-05T06:00:00Z")
	waitFor(t, "until_reached")
	game(t, 0, "alert", "delete", "app-down")
	clk.Advance(t, time.Second)
	game(t, 0, "speed", "max")
	t.Setenv(GameEnv, id) // an ended game is no unfinished game: named from here
	waitFor(t, "ended")
	if out, _ := game(t, 0, "result"); !strings.HasPrefix(out, "result: ") {
		t.Fatalf("the result: %q", out)
	}

	raw, err := cl.Save(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	liveDoc, err := save.Read(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if liveDoc.Status != save.StatusEnded || len(liveDoc.Actions) != 5 {
		t.Fatalf("the live save: status %s, %d actions %+v", liveDoc.Status, len(liveDoc.Actions), liveDoc.Actions)
	}

	// The author path: the same action log, stepped.
	path := filepath.Join(t.TempDir(), "game.json")
	author(t, 0, "new", scenarioPath, "--save", path)
	for _, a := range liveDoc.Actions {
		if n := a.Tick - readSave(t, path).Tick; n > 0 {
			author(t, 0, "advance", path, strconv.FormatInt(n, 10)+"s")
		}
		switch a.Kind {
		case "alert_set":
			author(t, 0, "alert", path, "set", param(t, a, "rule"), param(t, a, "condition"))
		case "alert_delete", "alert_ack":
			author(t, 0, "alert", path, strings.TrimPrefix(a.Kind, "alert_"), param(t, a, "rule"))
		default:
			args := []string{"act", path, a.Kind, a.Target}
			for _, k := range sortedKeys(a.Params) {
				args = append(args, "--param", k+"="+string(a.Params[k]))
			}
			author(t, 0, args...)
		}
	}
	author(t, 0, "run", path, "--until", "month-end")
	got, err := save.Encode(readSave(t, path))
	if err != nil {
		t.Fatal(err)
	}
	want, err := save.Encode(liveDoc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("the author path's save differs from the live game's:\nlive:   %.2000s\nauthor: %.2000s", want, got)
	}

	// The streams: the live one against the NDJSON stream of the save.
	livePath := filepath.Join(t.TempDir(), "live.json")
	if err := os.WriteFile(livePath, want, 0o600); err != nil {
		t.Fatal(err)
	}
	ndjson := filepath.Join(t.TempDir(), "stream.ndjson")
	if status, _, stderr := run("replay", livePath, "--stream", ndjson, "--cadence", e2eCadence); status != 0 {
		t.Fatalf("replay --stream: %d, %s", status, stderr)
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(string(readBytes(t, ndjson))), "\n") {
		lines = append(lines, normalised(t, l, false))
	}
	var liveLines []string
	speeds := 0
	select {
	case data := <-liveMsgs:
		for _, d := range data {
			if n := normalised(t, d, true); n != "" {
				liveLines = append(liveLines, n)
			} else {
				speeds++
			}
		}
	case <-ctx.Done():
		t.Fatal("the live stream never ended")
	}
	t.Logf("the live game's actions %+v; %d messages and %d speed messages live", liveDoc.Actions, len(liveLines), speeds)
	if speeds == 0 {
		t.Fatal("the live stream carried no speed message")
	}
	if len(liveLines) != len(lines) {
		t.Fatalf("%d messages live, %d in the NDJSON stream", len(liveLines), len(lines))
	}
	for i := range lines {
		if liveLines[i] != lines[i] {
			t.Fatalf("message %d:\nlive:   %s\nNDJSON: %s", i, liveLines[i], lines[i])
		}
	}
}

// waitDoc is what the end-to-end test reads of a wait.
type waitDoc struct {
	Reason string       `json:"reason"`
	Tick   int64        `json:"tick"`
	Alerts []view.Alert `json:"alerts"`
}

// waitFor runs game wait, which returns at once or when the run it
// follows stops, and fails the test on another reason than want.
func waitFor(t *testing.T, want string) waitDoc {
	t.Helper()
	out, _ := game(t, 0, "wait", "--json")
	var w waitDoc
	if err := json.Unmarshal([]byte(out), &w); err != nil {
		t.Fatal(err)
	}
	if w.Reason != want {
		t.Fatalf("game wait: %s, want %s: %s", w.Reason, want, out)
	}
	return w
}

// param is an alert action's string parameter.
func param(t *testing.T, a save.Action, name string) string {
	t.Helper()
	var s string
	if err := json.Unmarshal(a.Params[name], &s); err != nil {
		t.Fatalf("%s's %s: %v", a.Kind, name, err)
	}
	return s
}

// normalised is a stream message as both streams carry it, its JSON with
// keys sorted: no seq, no game id in the hello, no speed in a frame; a
// live speed message is "".
func normalised(t *testing.T, data string, live bool) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(data), &m); err != nil {
		t.Fatalf("a stream message %q: %v", data, err)
	}
	switch m["type"] {
	case "speed":
		if !live {
			t.Fatalf("a speed message in the NDJSON stream: %s", data)
		}
		return ""
	case "hello":
		if live && m["game"] == nil {
			t.Fatalf("a live hello without its game: %s", data)
		}
		m["game"] = nil
	case "frame":
		if _, has := m["speed"]; has != live {
			t.Fatalf("a frame's speed, live %v: %s", live, data)
		}
		delete(m, "speed")
	}
	delete(m, "seq")
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
