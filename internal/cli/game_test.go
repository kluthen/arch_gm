package cli

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/httpapi"
	"github.com/kluthen/arch_gm/internal/live"
)

// testServer is an API server on loopback over a driver whose scenarios
// root is root, counting the requests it is sent.
type testServer struct {
	base     string
	d        *live.Driver
	requests atomic.Int64
}

// newTestServer starts a server on clk (nil for the real clock), in
// author mode when author is set.
func newTestServer(t *testing.T, root string, author bool, clk live.Clock) *testServer {
	t.Helper()
	d, err := live.Open(live.Options{Set: registries(), Scenarios: root, Clock: clk,
		Logf: func(f string, a ...any) { t.Errorf(f, a...) }})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ts := &testServer{base: "http://" + ln.Addr().String(), d: d}
	s := httpapi.New(httpapi.Config{Driver: d, Set: registries(), PublicAddr: ln.Addr().String(), Author: author})
	hs := s.HTTPServer(ln.Addr().String())
	inner := hs.Handler
	hs.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ts.requests.Add(1)
		inner.ServeHTTP(w, r)
	})
	go func() { _ = hs.Serve(ln) }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.Shutdown(ctx, hs)
	})
	return ts
}

// game runs a player command and fails the test on a status other than
// want; it returns stdout and stderr.
func game(t *testing.T, want int, args ...string) (stdout, stderr string) {
	t.Helper()
	status, stdout, stderr := run(append([]string{"game"}, args...)...)
	if status != want {
		t.Fatalf("archgm game %s: status %d, want %d (stdout %q, stderr %q)", strings.Join(args, " "), status, want, stdout, stderr)
	}
	return stdout, stderr
}

// eventually polls cond for up to 10 s of real time: a live game applies
// a submission when the tick it is stamped with runs.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("never: %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// The server is --server, else ARCHGM_SERVER, else the default address;
// a URL that is not a server's base is a usage error.
//
// @test-link [[api_player_client]]
func TestGameCommandsResolveTheServer(t *testing.T) {
	ts := newTestServer(t, scenariosRoot(t), false, nil)
	t.Setenv(ServerEnv, "")
	t.Setenv(GameEnv, "")
	// No server named: the default address, which a transport failure
	// names (status 2).
	_, stderr := game(t, 2, "list")
	if !strings.Contains(stderr, "127.0.0.1:8765") {
		t.Fatalf("the default server: %q", stderr)
	}
	t.Setenv(ServerEnv, ts.base)
	if out, _ := game(t, 0, "list", "--json"); !strings.Contains(out, `"games": []`) {
		t.Fatalf("ARCHGM_SERVER: %q", out)
	}
	t.Setenv(ServerEnv, "http://"+freePort(t))
	if out, _ := game(t, 0, "list", "--server", ts.base, "--json"); !strings.Contains(out, `"games": []`) {
		t.Fatalf("--server over ARCHGM_SERVER: %q", out)
	}
	for _, bad := range []string{"https://127.0.0.1:1", "127.0.0.1:8765", "http://127.0.0.1", "http://127.0.0.1:1/v1"} {
		before := ts.requests.Load()
		game(t, 2, "list", "--server", bad)
		if ts.requests.Load() != before {
			t.Fatalf("--server %s sent a request", bad)
		}
	}
}

// The game is --game, else ARCHGM_GAME, else the only unfinished game,
// found by one listing; none or several is a usage error naming them,
// with no other request sent.
//
// @test-link [[api_player_client]]
// @test-link [[req_player_cli]]
func TestGameCommandsResolveTheGame(t *testing.T) {
	ts := newTestServer(t, scenariosRoot(t), false, nil)
	t.Setenv(ServerEnv, ts.base)
	t.Setenv(GameEnv, "")

	ts.requests.Store(0)
	_, stderr := game(t, 2, "state")
	if ts.requests.Load() != 1 || !strings.Contains(stderr, "no unfinished game") || !strings.Contains(stderr, "--game") {
		t.Fatalf("no game: %d requests, %q", ts.requests.Load(), stderr)
	}

	first, _ := game(t, 0, "new", "few-days")
	first = strings.TrimSpace(first)
	ts.requests.Store(0)
	out, _ := game(t, 0, "state", "--json")
	if ts.requests.Load() != 2 || !strings.Contains(out, `"tick": 0`) {
		t.Fatalf("one game: %d requests, %q", ts.requests.Load(), out)
	}

	second, _ := game(t, 0, "new", "few-days")
	second = strings.TrimSpace(second)
	ts.requests.Store(0)
	_, stderr = game(t, 2, "join")
	if ts.requests.Load() != 1 || !strings.Contains(stderr, first) || !strings.Contains(stderr, second) || !strings.Contains(stderr, "--game") {
		t.Fatalf("two games: %d requests, %q", ts.requests.Load(), stderr)
	}

	// Named, no listing: by ARCHGM_GAME, and by --game over it.
	t.Setenv(GameEnv, first)
	ts.requests.Store(0)
	if out, _ := game(t, 0, "join", "--json"); ts.requests.Load() != 1 || !strings.Contains(out, `"id": "`+first+`"`) {
		t.Fatalf("ARCHGM_GAME: %d requests, %q", ts.requests.Load(), out)
	}
	ts.requests.Store(0)
	if out, _ := game(t, 0, "join", "--game", second, "--json"); ts.requests.Load() != 1 || !strings.Contains(out, `"id": "`+second+`"`) {
		t.Fatalf("--game: %d requests, %q", ts.requests.Load(), out)
	}

	// With the second deleted, the first is the only unfinished game.
	if err := ts.d.Delete(second); err != nil {
		t.Fatal(err)
	}
	t.Setenv(GameEnv, "")
	ts.requests.Store(0)
	if out, _ := game(t, 0, "leave", "--json"); ts.requests.Load() != 2 || !strings.Contains(out, `"id": "`+first+`"`) {
		t.Fatalf("one game left: %d requests, %q", ts.requests.Load(), out)
	}
}

// Under ARCHGM_PLAYER_ONLY=1, --server, --view omniscient and a missing
// ARCHGM_SERVER are refused forbidden_for_player, status 1, before any
// request; the player commands otherwise work.
//
// @test-link [[api_player_client]]
// @test-link [[rule_player_only_mode]]
func TestGameCommandsUnderPlayerOnly(t *testing.T) {
	ts := newTestServer(t, scenariosRoot(t), true, nil)
	t.Setenv(PlayerOnlyEnv, "1")
	t.Setenv(ServerEnv, ts.base)
	t.Setenv(GameEnv, "")
	id, _ := game(t, 0, "new", "few-days")
	id = strings.TrimSpace(id)

	ts.requests.Store(0)
	for _, args := range [][]string{
		{"list", "--server", ts.base},
		{"state", "--server=" + ts.base},
		{"state", "--view", "omniscient"},
		{"state", "-view=omniscient", "--game", id},
		{"result", "--json", "--server", ts.base},
	} {
		stdout, stderr := game(t, 1, args...)
		if !strings.Contains(stderr, "forbidden_for_player") {
			t.Errorf("%v: stderr %q", args, stderr)
		}
		if (args[1] == "--json") != strings.Contains(stdout, `"code": "forbidden_for_player"`) {
			t.Errorf("%v: stdout %q", args, stdout)
		}
	}
	t.Setenv(ServerEnv, "")
	if _, stderr := game(t, 1, "list"); !strings.Contains(stderr, "forbidden_for_player") || !strings.Contains(stderr, ServerEnv) {
		t.Errorf("no ARCHGM_SERVER: %q", stderr)
	}
	if n := ts.requests.Load(); n != 0 {
		t.Fatalf("the refusals sent %d requests", n)
	}

	t.Setenv(ServerEnv, ts.base)
	if out, _ := game(t, 0, "state", "--view", "player", "--json"); !strings.Contains(out, `"id": "`+id+`"`) && !strings.Contains(out, `"tick": 0`) {
		t.Fatalf("the player view under player-only: %q", out)
	}
}

// Every player command works against a server, in text and with --json;
// a refusal is status 1 with its code (its document with --json), a
// transport failure status 2; no command writes a file.
//
// @test-link [[req_player_cli]]
// @test-link [[api_player_client]]
// @test-link [[rule_denials_visible_but_blocked]]
func TestGameCommandsPlayAGame(t *testing.T) {
	ts := newTestServer(t, scenariosRoot(t), false, nil)
	t.Setenv(ServerEnv, ts.base)
	t.Setenv(GameEnv, "")
	t.Chdir(t.TempDir())

	id, _ := game(t, 0, "new", "few-days")
	id = strings.TrimSpace(id)
	if out, _ := game(t, 0, "list"); !strings.Contains(out, id+": few-days") || !strings.Contains(out, "stopped") {
		t.Fatalf("list: %q", out)
	}
	if out, _ := game(t, 0, "wait"); !strings.HasPrefix(out, "stopped at tick 0") {
		t.Fatalf("wait on a game nobody joined: %q", out)
	}
	if out, _ := game(t, 0, "join"); !strings.Contains(out, "game "+id+": running at x1") {
		t.Fatalf("join: %q", out)
	}
	// state's text is one request to the game, preceded by one
	// GET /v1/games when it has to find the game itself.
	ts.requests.Store(0)
	out, _ := game(t, 0, "state")
	if n := ts.requests.Load(); n != 2 {
		t.Fatalf("state finding its game sent %d requests, want 2", n)
	}
	ts.requests.Store(0)
	if again, _ := game(t, 0, "state", "--game", id); ts.requests.Load() != 1 || !strings.Contains(again, "box app") {
		t.Fatalf("state --game sent %d requests, want 1: %q", ts.requests.Load(), again)
	}
	if !strings.Contains(out, "customers ") || !strings.Contains(out, "box app") {
		t.Fatalf("state: %q", out)
	}
	// Each segment's line gives its MRR from the state document; the
	// signals (tickets, social) are read with history, not state.
	if !regexp.MustCompile(`(?m)^segment bakeries \(UTC\+01:00\): \d+ customers at 49\.00 a month, MRR \d+\.\d\d$`).MatchString(out) ||
		strings.Contains(out, "tickets") || regexp.MustCompile(`(?m)^social `).MatchString(out) {
		t.Fatalf("state's segment line: %q", out)
	}
	// The segments' local times follow the UTC instant.
	if !strings.Contains(out, "Z (20") {
		t.Fatalf("state's local times: %q", out)
	}
	if out, _ := game(t, 0, "actions"); !strings.Contains(out, "actions at tick") || !strings.Contains(out, "resize app") {
		t.Fatalf("actions: %q", out)
	}
	if out, _ := game(t, 0, "alert", "set", "app-cpu", "app.cpu>90"); !strings.HasPrefix(out, "accepted, stamped tick") {
		t.Fatalf("alert set: %q", out)
	}
	// The rule is set when the tick it is stamped with runs.
	eventually(t, "alert list shows the rule", func() bool {
		out, _ := game(t, 0, "alert", "list")
		return strings.Contains(out, "alert app-cpu: app.cpu>90")
	})
	if out, _ := game(t, 0, "act", "resize", "app", "--param", "size=vm-2", "--json"); !strings.Contains(out, `"tick":`) {
		t.Fatalf("act: %q", out)
	}
	// One action per box per tick, or a later tick: either way a refusal
	// of a second, unknown action is status 1 with its code.
	stdout, stderr := game(t, 1, "act", "no-such-action", "app", "--json")
	var refusal map[string]any
	if err := json.Unmarshal([]byte(stdout), &refusal); err != nil || refusal["code"] == nil || !strings.Contains(stderr, refusal["code"].(string)) {
		t.Fatalf("a refused action: stdout %q, stderr %q", stdout, stderr)
	}
	if _, stderr := game(t, 1, "speed", "7"); !strings.Contains(stderr, "invalid_speed") {
		t.Fatalf("speed 7: %q", stderr)
	}
	if out, _ := game(t, 0, "speed", "10"); !strings.Contains(out, "at x10") {
		t.Fatalf("speed 10: %q", out)
	}
	if out, _ := game(t, 0, "alert", "delete", "app-cpu", "--json"); !strings.Contains(out, `"tick":`) {
		t.Fatalf("alert delete: %q", out)
	}
	if _, stderr := game(t, 1, "alert", "ack", "never-set"); !strings.Contains(stderr, "no_such_rule") {
		t.Fatalf("alert ack of a rule never set: %q", stderr)
	}
	if out, _ := game(t, 0, "wait", "--timeout", "1s", "--json"); !strings.Contains(out, `"reason": "timeout"`) {
		t.Fatalf("wait --timeout 1s: %q", out)
	}
	if out, _ := game(t, 0, "history", "customers", "--json"); !strings.Contains(out, `"observable": "customers"`) {
		t.Fatalf("history: %q", out)
	}
	if out, _ := game(t, 0, "notices"); !strings.Contains(out, "next --since ") {
		t.Fatalf("notices: %q", out)
	}
	if out, _ := game(t, 0, "ledger", "--since", "0"); !strings.Contains(out, "next --since ") {
		t.Fatalf("ledger: %q", out)
	}
	if out, _ := game(t, 0, "result"); !strings.Contains(out, "no result") {
		t.Fatalf("result: %q", out)
	}
	if out, _ := game(t, 0, "result", "--json"); strings.TrimSpace(out) != "null" {
		t.Fatalf("result --json: %q", out)
	}
	if out, _ := game(t, 0, "leave"); !strings.Contains(out, "stopped") {
		t.Fatalf("leave: %q", out)
	}
	game(t, 2, "state", "--game", id, "--server", "http://"+freePort(t)) // nothing listens there
	game(t, 2, "act")                                                    // no kind
	game(t, 2, "alert", "set", "only-a-rule")
	game(t, 2, "wait", "--timeout", "soon")

	entries, err := os.ReadDir(".")
	if err != nil || len(entries) != 0 {
		t.Fatalf("the commands wrote %v (%v)", entries, err)
	}
}

// archgm game act answers an offer as it acts on a box, its id the
// target; game state prints the offers, their effects in the server's
// words, and the cash coming.
//
// @test-link [[req_player_cli]]
// @test-link [[specification_v03_view_documents]]
func TestGameActAnswersAnOffer(t *testing.T) {
	path := scenarioWith(t, fewDaysYAML,
		"actions: [restart, resize]", "actions: [restart, resize, accept_offer, decline_offer]",
		"events:\n", `events:
  - id: deal
    kind: opportunity
    timing: {at: "2027-01-04T01:00:00Z"}
    params: {category: business, title: "A grant", offer: "Money.", answer_within: "1h", effects: [{kind: cash, amount: "5000.00"}]}
    expect: offered
`)
	ts := newTestServer(t, filepath.Dir(filepath.Dir(path)), false, nil)
	t.Setenv(ServerEnv, ts.base)
	t.Setenv(GameEnv, "")
	t.Setenv(PlayerOnlyEnv, "")
	id, _ := game(t, 0, "new", "few-days")
	t.Setenv(GameEnv, strings.TrimSpace(id))
	game(t, 0, "join")
	game(t, 0, "speed", "max")
	waitFor(t, "offer")
	out, _ := game(t, 0, "state")
	if !strings.Contains(out, "offer deal (business): A grant, open, answer by 2027-01-04T02:00:00Z") ||
		!strings.Contains(out, "  if accepted: ") || !strings.Contains(out, "upcoming:\n") {
		t.Fatalf("the state before the answer:\n%s", out)
	}
	game(t, 0, "act", "accept_offer", "deal")
	eventually(t, "the offer accepted", func() bool {
		out, _ := game(t, 0, "state")
		return strings.Contains(out, "offer deal (business): A grant, accepted at ")
	})
	out, _ = game(t, 0, "state", "--json")
	if !strings.Contains(out, `"status": "accepted"`) || !strings.Contains(out, `"kind": "cash"`) {
		t.Fatalf("the state's offers: %s", out)
	}
}

// The actions text prints what the listing carries: each entry's label in
// words, each option's figures (a size's, a model's label, price, lead
// time and most, a doer's delay and cost) and open_ticket's supplier,
// expected-by instant and cost.
//
// @test-link [[req_player_cli]]
// @test-link [[entity_actions_listing]]
func TestActionsTextCarriesTheFigures(t *testing.T) {
	n := func(v int64) *int64 { return &v }
	l := avail.Listing{Tick: 60, Actions: []avail.ListedAction{
		{Kind: "resize", Target: "app", Label: "Resize App server", Params: map[string]avail.ParamChoice{
			"size": {Type: "enum", Values: []avail.Option{{ID: "vm-2", VCPU: 2, RAMMB: 4096, DiskGB: 40, PricePerMonth: "20.00"}}}}},
		{Kind: "rebuild_array", Target: "app", Label: "Rebuild array of App server", Params: map[string]avail.ParamChoice{}},
		{Kind: "order_part", Target: "office", Label: "Order a part for The office", Params: map[string]avail.ParamChoice{
			"model": {Type: "enum", Values: []avail.Option{{ID: "hdd-4tb-nas", Label: "4 TB NAS disk", Price: "120.00", LeadTime: n(172800), MaxCount: n(10)}}},
			"count": {Type: "integer"}}},
		{Kind: "swap_part", Target: "d1", Label: "Swap Disk d1 of App server", Params: map[string]avail.ParamChoice{
			"by": {Type: "enum", Optional: true, Values: []avail.Option{{ID: "remote_hands", Delay: n(0), Cost: "60.00"}, {ID: "self", Delay: n(2400), Cost: "6.00"}}}}},
		{Kind: "open_ticket", Target: "line1", Label: "Open a repair ticket on Internet line line1 at The office",
			Params:     map[string]avail.ParamChoice{"about": {Type: "enum", Optional: true, Values: []avail.Option{{ID: "down"}, {ID: "slow"}}}},
			Supplier:   &avail.Supplier{ID: "isp:isp-pro", Kind: "isp", Label: "Pro internet line"},
			ExpectedBy: "2027-01-11T16:00:00Z", Cost: "0.00", CostNote: "included"},
	}}
	var b strings.Builder
	writeActions(&b, l)
	want := "actions at tick 60:\n" +
		"resize app: Resize App server; size: vm-2 (2 vCPU, 4096 MB RAM, 40 GB disk, 20.00 a month)\n" +
		"rebuild_array app: Rebuild array of App server\n" +
		"order_part office: Order a part for The office; count: integer; model: hdd-4tb-nas (4 TB NAS disk, 120.00, lead time 2d, at most 10)\n" +
		"swap_part d1: Swap Disk d1 of App server; by (optional): remote_hands (at once, 60.00), self (in 40m, 6.00)\n" +
		"open_ticket line1: Open a repair ticket on Internet line line1 at The office; about (optional): down, slow; " +
		"supplier: Pro internet line (isp); expected by 2027-01-11T16:00:00Z; cost: 0.00 (included)\n"
	if b.String() != want {
		t.Errorf("the actions text:\n%s\nwant:\n%s", b.String(), want)
	}
}
