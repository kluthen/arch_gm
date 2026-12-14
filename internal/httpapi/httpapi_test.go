package httpapi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
)

const fewDays = "../../testdata/scenarios/valid/few-days/scenario.yaml"

func registries(t testing.TB) *registry.Set {
	t.Helper()
	s := registry.NewSet()
	if err := content.Register(s); err != nil {
		t.Fatal(err)
	}
	return s
}

// harness is a server on the real clock over a driver whose scenarios
// root holds few-days, listening on loopback.
type harness struct {
	t      *testing.T
	set    *registry.Set
	root   string
	data   string
	d      *live.Driver
	s      *Server
	hs     *http.Server
	public string // host:port
	logs   *logBuffer
}

type logBuffer struct {
	mu    sync.Mutex
	lines []string
}

func (l *logBuffer) logf(f string, a ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, f)
}

// newHarness starts a server with cfg's mode (Driver, Set, PublicAddr and
// Logf are the harness's); edit, when set, changes it before it serves.
func newHarness(t *testing.T, cfg Config, edit func(*Server)) *harness {
	t.Helper()
	h := &harness{t: t, set: registries(t), root: t.TempDir(), data: t.TempDir(), logs: &logBuffer{}}
	text, err := os.ReadFile(fewDays)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(h.root, "few-days"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.root, "few-days", "scenario.yaml"), text, 0o644); err != nil {
		t.Fatal(err)
	}
	h.d, err = live.Open(live.Options{Set: h.set, Scenarios: h.root, Data: h.data, Logf: h.logs.logf})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h.public = ln.Addr().String()
	cfg.Driver, cfg.Set, cfg.PublicAddr, cfg.Logf = h.d, h.set, h.public, h.logs.logf
	h.s = New(cfg)
	if edit != nil {
		edit(h.s)
	}
	h.hs = h.s.HTTPServer(h.public)
	go func() { _ = h.hs.Serve(ln) }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.s.Shutdown(ctx, h.hs)
	})
	return h
}

// reply is a response: its status and body.
type reply struct {
	status int
	body   []byte
}

// doc decodes the reply's body.
func (r reply) doc(t *testing.T) map[string]any {
	t.Helper()
	var d map[string]any
	if err := json.Unmarshal(r.body, &d); err != nil {
		t.Fatalf("the body %q: %v", r.body, err)
	}
	return d
}

// request sends a request to the server; body, when not nil, is sent as
// application/json; hdr adds or replaces headers.
func (h *harness) request(method, path string, body any, hdr ...string) reply {
	h.t.Helper()
	var rd io.Reader
	if body != nil {
		switch b := body.(type) {
		case string:
			rd = strings.NewReader(b)
		case []byte:
			rd = bytes.NewReader(b)
		default:
			data, err := json.Marshal(b)
			if err != nil {
				h.t.Fatal(err)
			}
			rd = bytes.NewReader(data)
		}
	}
	req, err := http.NewRequest(method, "http://"+h.public+path, rd)
	if err != nil {
		h.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		if hdr[i] == "Host" {
			req.Host = hdr[i+1]
		} else {
			req.Header.Set(hdr[i], hdr[i+1])
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		h.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		h.t.Fatal(err)
	}
	return reply{resp.StatusCode, data}
}

// ok checks a request's status and returns its document.
func (h *harness) ok(want int, method, path string, body any, hdr ...string) map[string]any {
	h.t.Helper()
	r := h.request(method, path, body, hdr...)
	if r.status != want {
		h.t.Fatalf("%s %s: status %d, want %d: %s", method, path, r.status, want, r.body)
	}
	return r.doc(h.t)
}

// refused checks that a request is refused with status and code, and, when
// path is not empty, the error's path.
func (h *harness) refused(status int, code, errPath, method, path string, body any, hdr ...string) {
	h.t.Helper()
	r := h.request(method, path, body, hdr...)
	d := r.doc(h.t)
	if r.status != status || d["code"] != code || d["api"] != float64(1) {
		h.t.Fatalf("%s %s: status %d %s, want %d %s", method, path, r.status, r.body, status, code)
	}
	if errPath != "" && d["path"] != errPath {
		h.t.Fatalf("%s %s: path %v, want %s", method, path, d["path"], errPath)
	}
}

// create creates a game of few-days and returns its id.
func (h *harness) create() string {
	h.t.Helper()
	d := h.ok(http.StatusCreated, "POST", "/v1/games", map[string]any{"scenario": "few-days"})
	return d["id"].(string)
}

// settled polls the game's state until cond holds: a request is served
// after the batch its arrival woke the game for, so a read right after a
// request can come before what it caused.
func (h *harness) settled(id string, cond func(state map[string]any) bool) map[string]any {
	h.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		d := h.ok(http.StatusOK, "GET", "/v1/games/"+id, nil)
		if cond(d) {
			return d
		}
		if time.Now().After(deadline) {
			h.t.Fatalf("the game never settled: tick %v", d["tick"])
		}
		time.Sleep(time.Millisecond)
	}
}

// sse reads a server-sent events stream.
type sse struct {
	resp *http.Response
	r    *bufio.Reader
}

// event is one server-sent event.
type event struct {
	name, id string
	data     map[string]any
}

func (h *harness) openStream(path string, hdr ...string) *sse {
	h.t.Helper()
	req, err := http.NewRequest("GET", "http://"+h.public+path, nil)
	if err != nil {
		h.t.Fatal(err)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		h.t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "text/event-stream" {
		body, _ := io.ReadAll(resp.Body)
		h.t.Fatalf("the stream: %d %s", resp.StatusCode, body)
	}
	h.t.Cleanup(func() { resp.Body.Close() })
	return &sse{resp: resp, r: bufio.NewReader(resp.Body)}
}

// next is the next event, or io.EOF once the stream has closed.
func (s *sse) next() (event, error) {
	var e event
	for {
		line, err := s.r.ReadString('\n')
		if err != nil {
			return e, err
		}
		line = strings.TrimSuffix(line, "\n")
		switch {
		case line == "":
			return e, nil
		case strings.HasPrefix(line, "event: "):
			e.name = line[len("event: "):]
		case strings.HasPrefix(line, "id: "):
			e.id = line[len("id: "):]
		case strings.HasPrefix(line, "data: "):
			if err := json.Unmarshal([]byte(line[len("data: "):]), &e.data); err != nil {
				return e, err
			}
		}
	}
}

// A game is created, listed, joined, read, acted on and left through the
// routes, each answering its document; a journal read again with since set
// to the returned tick repeats no entry.
//
// @test-link [[api_http_server]]
// @test-link [[req_http_api]]
func TestRoutesAnswerTheirDocuments(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	id := h.create()
	if id != "few-days-1" {
		t.Fatalf("id %s", id)
	}

	list := h.ok(http.StatusOK, "GET", "/v1/games", nil)
	games := list["games"].([]any)
	g := games[0].(map[string]any)
	if list["api"] != float64(1) || len(games) != 1 || g["id"] != id || g["status"] != "stopped" || g["tick"] != float64(0) ||
		g["time"] != "2027-01-04T00:00:00Z" || g["outcome"] != nil || g["reason"] != nil || g["leased"] != false || g["created"] == nil || len(g) != 9 {
		t.Fatalf("the listing: %v", list)
	}
	if sc := g["scenario"].(map[string]any); sc["id"] != "few-days" || sc["title"] != "Ten customers, one server, three days" {
		t.Fatalf("the listing's scenario: %v", sc)
	}
	if _, present := g["outcome"]; !present {
		t.Fatal("outcome is left out instead of null")
	}

	joined := h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", nil)
	if joined["status"] != "running" || joined["id"] != id || joined["speed"].(map[string]any)["target"] != "1" {
		t.Fatalf("join: %v", joined)
	}
	h.refused(http.StatusConflict, "already_joined", "", "POST", "/v1/games/"+id+"/join", nil)
	h.ok(http.StatusOK, "PUT", "/v1/games/"+id+"/speed", map[string]any{"speed": 10000})
	h.settled(id, func(d map[string]any) bool { return d["tick"].(float64) >= 120 })
	h.refused(http.StatusBadRequest, "invalid_speed", "speed", "PUT", "/v1/games/"+id+"/speed", map[string]any{"speed": 0})
	h.refused(http.StatusBadRequest, "invalid_speed", "speed", "PUT", "/v1/games/"+id+"/speed", map[string]any{"speed": "10"})

	if d := h.ok(http.StatusOK, "GET", "/v1/games/"+id+"/actions", nil); d["actions"] == nil {
		t.Fatalf("actions: %v", d)
	}
	acc := h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/alerts", map[string]any{"rule": "few", "condition": "customers<100"})
	if acc["api"] != float64(1) || acc["tick"] == nil || len(acc) != 2 {
		t.Fatalf("alert set: %v", acc)
	}
	h.refused(http.StatusNotFound, "no_such_rule", "", "POST", "/v1/games/"+id+"/alerts/none/ack", nil)
	if d := h.ok(http.StatusOK, "GET", "/v1/games/"+id+"/history/customers", nil); d["observable"] != "customers" || d["unit"] != "count" {
		t.Fatalf("history: %v", d)
	}
	h.refused(http.StatusBadRequest, "unknown_observable", "", "GET", "/v1/games/"+id+"/history/nothing", nil)
	if r := h.request("GET", "/v1/games/"+id+"/result", nil); r.status != http.StatusOK || strings.TrimSpace(string(r.body)) != "null" {
		t.Fatalf("result while running: %d %s", r.status, r.body)
	}

	for _, j := range []struct{ route, name string }{{"notices", "notices"}, {"ledger", "ledger"}, {"alert-log", "alert_log"}, {"alerts", "alerts"}} {
		d := h.ok(http.StatusOK, "GET", "/v1/games/"+id+"/"+j.route, nil)
		entries, isList := d[j.name].([]any)
		keys := 3
		if j.name == "alerts" {
			keys = 4 // and the game's limit on alert rules
		}
		if d["api"] != float64(1) || d["tick"] == nil || !isList || len(d) != keys {
			t.Fatalf("%s: %v", j.route, d)
		}
		if j.name == "notices" && len(entries) == 0 {
			t.Fatalf("no notice: %v", d)
		}
		if j.name == "alerts" {
			continue
		}
		tick := int64(d["tick"].(float64))
		// Leave, so nothing happens between the two reads.
		if j.name == "notices" {
			h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/leave", nil)
			d = h.ok(http.StatusOK, "GET", "/v1/games/"+id+"/"+j.route, nil)
			tick = int64(d["tick"].(float64))
		}
		again := h.ok(http.StatusOK, "GET", "/v1/games/"+id+"/"+j.route+"?since="+itoa(tick), nil)
		if n := len(again[j.name].([]any)); n != 0 {
			t.Fatalf("%s read again from tick %d repeats %d entries", j.route, tick, n)
		}
	}
	h.refused(http.StatusConflict, "not_joined", "", "POST", "/v1/games/"+id+"/actions",
		map[string]any{"kind": "restart", "target": "app", "params": map[string]any{}})
	h.refused(http.StatusBadRequest, "invalid_params", "since", "GET", "/v1/games/"+id+"/notices?since=-1", nil)

	h.refused(http.StatusNotFound, "no_such_game", "", "GET", "/v1/games/nothing-1", nil)
	h.refused(http.StatusNotFound, "invalid_request", "", "GET", "/v1/nothing", nil)
	h.refused(http.StatusMethodNotAllowed, "invalid_request", "", "PATCH", "/v1/games", nil)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// PUT speed {speed: max, until} with until at the game's time is refused
// invalid_params, path until.
//
// @test-link [[rule_run_until_bound]]
// @test-link [[api_http_server]]
func TestRunUntilBoundNotAfterTheGameIsRefused(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	id := h.create()
	h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", nil)
	h.refused(http.StatusBadRequest, "invalid_params", "until", "PUT", "/v1/games/"+id+"/speed",
		map[string]any{"speed": "max", "until": "2027-01-04T00:00:00Z"})
}

// A stream opened with Last-Event-ID starts afresh at hello, seq 1.
//
// @test-link [[req_state_stream]]
// @test-link [[api_http_server]]
func TestStreamStartsAfresh(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	id := h.create()
	for range 2 {
		s := h.openStream("/v1/games/"+id+"/stream", "Last-Event-ID", "12")
		e, err := s.next()
		if err != nil || e.name != "hello" || e.id != "1" || e.data["seq"] != float64(1) || e.data["game"] != id {
			t.Fatalf("the first event: %+v %v", e, err)
		}
		s.resp.Body.Close()
	}
	h.refused(http.StatusBadRequest, "invalid_params", "cadence", "GET", "/v1/games/"+id+"/stream?cadence=0s", nil)
	h.refused(http.StatusBadRequest, "invalid_params", "cadence", "GET", "/v1/games/"+id+"/stream?cadence=500ms", nil)
}

// DELETE of a running game closes its stream without end, removes its
// three files and its listing entry; a route on its id is then refused
// no_such_game, and the next game created gets a new id.
//
// @test-link [[api_http_server]]
// @test-link [[module_live_driver]]
// @test-link [[specification_server_data_directory]]
func TestDeleteRunningGame(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	id := h.create()
	h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", nil)
	s := h.openStream("/v1/games/" + id + "/stream")
	if e, err := s.next(); err != nil || e.name != "hello" {
		t.Fatalf("hello: %+v %v", e, err)
	}
	save := live.SavePath(h.data, id)
	files := []string{save, save + ".snap", live.LogPath(h.data, id)}
	if err := os.WriteFile(files[1], []byte("a snapshot"), 0o644); err != nil {
		t.Fatal(err)
	}

	if d := h.ok(http.StatusOK, "DELETE", "/v1/games/"+id, nil); d["id"] != id || d["api"] != float64(1) || len(d) != 2 {
		t.Fatalf("delete: %v", d)
	}
	for {
		e, err := s.next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil || e.name == "end" {
			t.Fatalf("the stream after the deletion: %+v %v", e, err)
		}
	}
	for _, f := range files {
		if _, err := os.Stat(f); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s after the deletion: %v", f, err)
		}
	}
	if d := h.ok(http.StatusOK, "GET", "/v1/games", nil); len(d["games"].([]any)) != 0 {
		t.Fatalf("the listing: %v", d)
	}
	for _, r := range []struct{ method, path string }{
		{"GET", "/v1/games/" + id}, {"POST", "/v1/games/" + id + "/join"}, {"DELETE", "/v1/games/" + id}, {"GET", "/v1/games/" + id + "/notices"},
	} {
		h.refused(http.StatusNotFound, "no_such_game", "", r.method, r.path, nil)
	}
	if next := h.create(); next != "few-days-2" {
		t.Fatalf("the next id %s", next)
	}
}

// A shutdown leaves every running game with its save written and shutdown
// in its live log, closes its streams, and a request reaching a game then
// is refused shutting_down.
//
// @test-link [[api_http_server]]
// @test-link [[rule_server_writes_saves]]
func TestShutdownLeavesEveryRunningGame(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	id := h.create()
	h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", nil)
	h.ok(http.StatusOK, "PUT", "/v1/games/"+id+"/speed", map[string]any{"speed": 1000})
	h.settled(id, func(d map[string]any) bool { return d["tick"].(float64) >= 60 })
	s := h.openStream("/v1/games/" + id + "/stream")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.s.Shutdown(ctx, h.hs); err != nil {
		t.Fatal(err)
	}
	var last event
	for {
		e, err := s.next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		last = e
	}
	if last.name != "speed" || last.data["reason"] != "shutdown" {
		t.Fatalf("the stream's last event: %+v", last)
	}
	doc, err := save.ReadFile(live.SavePath(h.data, id))
	if err != nil || doc.Tick < 60 {
		t.Fatalf("the save: %v", err)
	}
	logged, err := os.ReadFile(live.LogPath(h.data, id))
	if err != nil || !strings.Contains(string(logged), `"reason":"shutdown"`) {
		t.Fatalf("the live log: %s %v", logged, err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "http://"+h.public+"/v1/games/"+id, nil)
	h.s.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"shutting_down"`) {
		t.Fatalf("a request after the shutdown: %d %s", rec.Code, rec.Body)
	}
}

// A request under /v1/ with a foreign Host, or with an Origin other than
// the two accepted (the public address's, and localhost's at its port), is
// refused forbidden_origin and changes nothing, on GET as on a write; the
// public address, localhost with its port, and either accepted origin,
// in any case, are served. /v1 itself is the API's and checked too.
//
// @test-link [[rule_host_and_origin_checked]]
// @test-link [[api_http_server]]
func TestForeignHostOrOriginRefused(t *testing.T) {
	h := newHarness(t, Config{}, withFakeUI)
	_, port, _ := net.SplitHostPort(h.public)
	create := map[string]any{"scenario": "few-days"}
	for _, hdr := range [][]string{
		{"Host", "attacker.example:" + port},
		{"Host", "localhost:1"},
		{"Origin", "http://attacker.example"},
		{"Origin", "null"},
		{"Origin", "http://localhost:1"},
		{"Origin", "https://localhost:" + port},
		{"Origin", "http://127.0.0.2:" + port},
	} {
		h.refused(http.StatusForbidden, "forbidden_origin", "", "POST", "/v1/games", create, hdr...)
		h.refused(http.StatusForbidden, "forbidden_origin", "", "GET", "/v1/games", nil, hdr...)
	}
	h.refused(http.StatusForbidden, "forbidden_origin", "", "GET", "/v1", nil, "Host", "attacker.example:"+port)
	h.refused(http.StatusForbidden, "forbidden_origin", "", "GET", "/v1/", nil, "Host", "attacker.example:"+port)
	if d := h.ok(http.StatusOK, "GET", "/v1/games", nil); len(d["games"].([]any)) != 0 {
		t.Fatalf("a refused request created a game: %v", d)
	}
	h.ok(http.StatusOK, "GET", "/v1/games", nil, "Host", "localhost:"+port)
	h.ok(http.StatusCreated, "POST", "/v1/games", create, "Origin", "http://"+h.public)
	h.ok(http.StatusCreated, "POST", "/v1/games", create, "Host", "localhost:"+port, "Origin", "http://localhost:"+port)
	h.ok(http.StatusCreated, "POST", "/v1/games", create, "Host", "LOCALHOST:"+port, "Origin", "HTTP://LocalHost:"+port)
}

// Two Origin headers are refused, even when each is an accepted one.
//
// @test-link [[rule_host_and_origin_checked]]
func TestTwoOriginsRefused(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	req, err := http.NewRequest("GET", "http://"+h.public+"/v1/games", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Origin", "http://"+h.public)
	req.Header.Add("Origin", "http://"+h.public)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("two Origin headers: %d, want 403", resp.StatusCode)
	}
}

// A public address without a port accepts no localhost origin.
//
// @test-link [[rule_host_and_origin_checked]]
func TestLocalhostOriginNeedsAPort(t *testing.T) {
	c := newHostCheck("game.example")
	for _, o := range []string{"http://localhost", "http://localhost:80"} {
		r := httptest.NewRequest("GET", "http://game.example/v1/games", nil)
		r.Header.Set("Origin", o)
		if c.check(r) == nil {
			t.Errorf("Origin %s accepted on a public address without a port", o)
		}
	}
	r := httptest.NewRequest("GET", "http://game.example/v1/games", nil)
	r.Header.Set("Origin", "http://GAME.example")
	if err := c.check(r); err != nil {
		t.Errorf("the public address's origin refused: %v", err)
	}
}

// A scenario is named by its id only: a file path, or an id the scenarios
// root does not hold, is refused invalid_params, path scenario.
//
// @test-link [[rule_scenarios_by_id_only]]
// @test-link [[api_http_server]]
func TestScenarioByIDOnly(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	for _, sc := range []string{"../few-days", "few-days/scenario.yaml", "/etc/passwd", h.root + "/few-days/scenario.yaml", "nothing", ""} {
		h.refused(http.StatusBadRequest, "invalid_params", "scenario", "POST", "/v1/games", map[string]any{"scenario": sc})
	}
}

// Without --author, the omniscient view (state, result, stream) is refused
// view_forbidden, a save download and a game from a scenario document or a
// save author_only; with it, each is served.
//
// @test-link [[rule_author_mode_server]]
// @test-link [[rule_omniscient_view_author_only]]
// @test-link [[rule_saves_author_only]]
// @test-link [[req_access_model]]
func TestAuthorOperationsNeedAuthor(t *testing.T) {
	a := newHarness(t, Config{Author: true}, nil)
	id := a.create()
	a.ok(http.StatusOK, "GET", "/v1/games/"+id+"?view=omniscient", nil)
	saved := a.ok(http.StatusOK, "GET", "/v1/games/"+id+"/save", nil)
	scenarioDoc := saved["scenario"].(map[string]any)["document"]
	a.ok(http.StatusCreated, "POST", "/v1/games", map[string]any{"save": saved})
	a.ok(http.StatusCreated, "POST", "/v1/games", map[string]any{"scenario_document": scenarioDoc})
	a.refused(http.StatusBadRequest, "invalid_params", "scenario_document", "POST", "/v1/games",
		map[string]any{"scenario_document": map[string]any{"format": "archgm/scenario"}})
	a.refused(http.StatusBadRequest, "invalid_request", "", "POST", "/v1/games",
		map[string]any{"scenario": "few-days", "save": saved})

	p := newHarness(t, Config{}, nil)
	pid := p.create()
	for _, path := range []string{"/v1/games/" + pid + "?view=omniscient", "/v1/games/" + pid + "/result?view=omniscient", "/v1/games/" + pid + "/stream?view=omniscient"} {
		p.refused(http.StatusForbidden, "view_forbidden", "view", "GET", path, nil)
	}
	p.refused(http.StatusForbidden, "author_only", "", "GET", "/v1/games/"+pid+"/save", nil)
	p.refused(http.StatusForbidden, "author_only", "", "POST", "/v1/games", map[string]any{"save": saved})
	p.refused(http.StatusForbidden, "author_only", "", "POST", "/v1/games", map[string]any{"scenario_document": scenarioDoc})
	p.refused(http.StatusBadRequest, "invalid_params", "view", "GET", "/v1/games/"+pid+"?view=everything", nil)
}

// A playtest server serves its scenario to a player: every author
// operation is refused, a game beyond --max-games and any deletion are
// refused playtest_limit, another scenario invalid_params.
//
// @test-link [[rule_playtest_mode_server]]
// @test-link [[rule_actor_follows_from_how_started]]
func TestPlaytestServerLimits(t *testing.T) {
	h := newHarness(t, Config{Playtest: "few-days", MaxGames: 1}, nil)
	id := h.create()
	h.refused(http.StatusForbidden, "playtest_limit", "", "POST", "/v1/games", map[string]any{"scenario": "few-days"})
	h.refused(http.StatusBadRequest, "invalid_params", "scenario", "POST", "/v1/games", map[string]any{"scenario": "another"})
	h.refused(http.StatusForbidden, "playtest_limit", "", "DELETE", "/v1/games/"+id, nil)
	h.refused(http.StatusForbidden, "view_forbidden", "view", "GET", "/v1/games/"+id+"?view=omniscient", nil)
	h.refused(http.StatusForbidden, "author_only", "", "GET", "/v1/games/"+id+"/save", nil)
	h.refused(http.StatusForbidden, "author_only", "", "POST", "/v1/games", map[string]any{"scenario_document": map[string]any{}})
	if d := h.ok(http.StatusOK, "GET", "/v1/games", nil); len(d["games"].([]any)) != 1 {
		t.Fatalf("the listing: %v", d)
	}
	// Even a server asked for --author never serves author operations in
	// playtest mode.
	both := newHarness(t, Config{Playtest: "few-days", MaxGames: 1, Author: true}, nil)
	bid := both.create()
	both.refused(http.StatusForbidden, "author_only", "", "GET", "/v1/games/"+bid+"/save", nil)
}

// A playtest server reads a body naming no scenario as its own scenario,
// within its game limit; any other server refuses it invalid_request, as
// it does a body naming two sources.
//
// @test-link [[rule_playtest_mode_server]]
// @test-link [[api_http_server]]
func TestCreateNamingNoScenario(t *testing.T) {
	h := newHarness(t, Config{Playtest: "few-days", MaxGames: 1}, nil)
	if d := h.ok(http.StatusCreated, "POST", "/v1/games", map[string]any{}); d["id"] != "few-days-1" {
		t.Fatalf("the game: %v", d)
	}
	h.refused(http.StatusForbidden, "playtest_limit", "", "POST", "/v1/games", map[string]any{})
	h.refused(http.StatusForbidden, "playtest_limit", "", "POST", "/v1/games", map[string]any{"scenario": "few-days"})

	p := newHarness(t, Config{}, nil)
	p.refused(http.StatusBadRequest, "invalid_request", "", "POST", "/v1/games", map[string]any{})
	p.refused(http.StatusBadRequest, "invalid_request", "", "POST", "/v1/games", map[string]any{"scenario": "few-days", "save": map[string]any{}})
	if d := p.ok(http.StatusOK, "GET", "/v1/games", nil); len(d["games"].([]any)) != 0 {
		t.Fatalf("a refused body created a game: %v", d)
	}
}

// A body over its cap is refused too_large, unknown fields and trailing
// data invalid_request, a body that is not JSON 415; an author's game
// from a document may be larger.
//
// @test-link [[rule_request_inputs_bounded]]
// @test-link [[api_http_server]]
func TestBodiesBounded(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	padded := `{"scenario": "few-days"` + strings.Repeat(" ", BodyCap) + `}`
	h.refused(http.StatusRequestEntityTooLarge, "too_large", "", "POST", "/v1/games", padded)
	h.refused(http.StatusBadRequest, "invalid_request", "", "POST", "/v1/games", `{"scenario": "few-days", "path": "/etc"}`)
	h.refused(http.StatusBadRequest, "invalid_request", "", "POST", "/v1/games", `{"scenario": "few-days"} {}`)
	h.refused(http.StatusBadRequest, "invalid_request", "", "POST", "/v1/games", `{"scenario": "few-days"`)
	h.refused(http.StatusUnsupportedMediaType, "invalid_request", "", "POST", "/v1/games", `{"scenario": "few-days"}`, "Content-Type", "text/plain")
	id := h.create()
	h.refused(http.StatusBadRequest, "invalid_request", "", "PUT", "/v1/games/"+id+"/speed", `{"speed": 10, "pause": true}`)
	if d := h.ok(http.StatusOK, "GET", "/v1/games", nil); len(d["games"].([]any)) != 1 {
		t.Fatalf("a refused body created a game: %v", d)
	}

	a := newHarness(t, Config{Author: true}, nil)
	a.ok(http.StatusCreated, "POST", "/v1/games", padded)
	a.refused(http.StatusRequestEntityTooLarge, "too_large", "", "POST", "/v1/games",
		`{"scenario": "few-days"`+strings.Repeat(" ", AuthorBodyCap)+`}`)

	hs := h.s.HTTPServer("x")
	if hs.ReadHeaderTimeout != 5*time.Second || hs.ReadTimeout != 30*time.Second || hs.WriteTimeout != 30*time.Second ||
		hs.IdleTimeout != 120*time.Second || hs.MaxHeaderBytes != 64<<10 {
		t.Fatalf("the timeouts: %+v", hs)
	}
}

// A wait and a stream outlive the server's write and read timeouts: the
// wait by its own timeout, the stream for as long as its subscriber reads.
// The timeouts are cut to 200 ms here, the wait to 1 s and the stream to
// 1.5 s, the 30 s, 300 s and an hour of the real server, scaled.
//
// @test-link [[rule_request_inputs_bounded]]
// @test-link [[api_http_server]]
func TestLongResponsesOutliveTheTimeouts(t *testing.T) {
	h := newHarness(t, Config{}, func(s *Server) { s.readTimeout, s.writeTimeout = 200*time.Millisecond, 200*time.Millisecond })
	id := h.create()
	h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", nil)
	start := time.Now()
	d := h.ok(http.StatusOK, "GET", "/v1/games/"+id+"/wait?timeout=1s", nil)
	if d["reason"] != "timeout" || time.Since(start) < time.Second {
		t.Fatalf("the wait: %v after %v", d, time.Since(start))
	}
	h.refused(http.StatusBadRequest, "invalid_params", "timeout", "GET", "/v1/games/"+id+"/wait?timeout=301s", nil)

	s := h.openStream("/v1/games/" + id + "/stream")
	start = time.Now()
	for time.Since(start) < 1500*time.Millisecond {
		if _, err := s.next(); err != nil {
			t.Fatalf("the stream after %v: %v", time.Since(start), err)
		}
	}
}

// The estimate request answers the estimate of an unsaved policy, a
// projection, without moving the game's time; it is refused invalid_params as
// set_policy would be, a delete on params.delete.
//
// @test-link [[rule_policy_estimate]]
func TestPolicyEstimateRoute(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	text, err := os.ReadFile("../../testdata/scenarios/valid/gateway-six-boxes/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := strings.NewReplacer(
		"id: gateway-six-boxes", "id: backups",
		`    - {id: db-1, for: database`, "    - {id: s3, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1, for: database",
		`size: db-1, data: {id: accounts, gb: 2}}`, "size: db-1, data: {id: accounts, gb: 2}}\n    - {id: backups-1, kind: object_storage, label: \"Backups\", size: s3}",
		"    db-auth-1: [db-1]", "    db-auth-1: [db-1]\n    backups-1: [s3]",
		"actions: [restart, resize]", "actions: [restart, resize, set_policy]",
	).Replace(string(text))
	if err := os.MkdirAll(filepath.Join(h.root, "backups"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.root, "backups", "scenario.yaml"), []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	id := h.ok(http.StatusCreated, "POST", "/v1/games", map[string]any{"scenario": "backups"})["id"].(string)
	state := func() string { return string(h.request("GET", "/v1/games/"+id+"?view=player", nil).body) }
	before := state()
	settings := map[string]any{"what": "data.accounts", "kind": "full", "every": "1d", "where": []string{"backups-1"}, "retention": "7d"}
	d := h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/policies/estimate", map[string]any{"params": settings})
	if d["projection"] != true || d["run_gb"] != float64(2) || len(d["targets"].([]any)) != 1 {
		t.Fatalf("estimate: %v", d)
	}
	settings["create"] = true
	if again := h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/policies/estimate", map[string]any{"params": settings}); again["run_gb"] != d["run_gb"] {
		t.Errorf("a create changed the estimate: %v", again)
	}
	if state() != before {
		t.Error("an estimate changed the game's state")
	}
	h.refused(http.StatusBadRequest, "invalid_params", "params.delete", "POST", "/v1/games/"+id+"/policies/estimate",
		map[string]any{"params": map[string]any{"delete": true}})
	settings["kind"] = "weekly"
	h.refused(http.StatusBadRequest, "invalid_params", "params.kind", "POST", "/v1/games/"+id+"/policies/estimate", map[string]any{"params": settings})
	h.refused(http.StatusNotFound, "no_such_game", "", "POST", "/v1/games/nothing-1/policies/estimate", map[string]any{"params": settings})
	if state() != before {
		t.Error("a refused estimate changed the game's state")
	}
}
