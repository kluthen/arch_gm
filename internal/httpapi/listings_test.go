package httpapi

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// fewDaysAs is few-days's text as scenario id, each pair of edits
// replacing a text that must be there once; noEvents as the last edit
// empties its events.
func fewDaysAs(t *testing.T, id string, edits ...string) string {
	t.Helper()
	data, err := os.ReadFile(fewDays)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "id: few-days\n", "id: "+id+"\n", 1)
	if len(edits)%2 == 1 && edits[len(edits)-1] == noEvents {
		at := strings.Index(text, "\nevents:\n")
		if at < 0 {
			t.Fatal("no events block")
		}
		text = text[:at] + "\nevents: []\n"
		edits = edits[:len(edits)-1]
	}
	for i := 0; i < len(edits); i += 2 {
		if n := strings.Count(text, edits[i]); n != 1 {
			t.Fatalf("edit %q: found %d times", edits[i], n)
		}
		text = strings.Replace(text, edits[i], edits[i+1], 1)
	}
	return text
}

// noEvents, as fewDaysAs's last edit, empties the scenario's events.
const noEvents = "<no events>"

// addScenario writes text as the scenario folder id under the harness's
// scenarios root.
func (h *harness) addScenario(id, text string) {
	h.t.Helper()
	if err := os.MkdirAll(filepath.Join(h.root, id), 0o755); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.root, id, scenario.FolderFile), []byte(text), 0o644); err != nil {
		h.t.Fatal(err)
	}
}

// logged reports whether the server logged a line containing text.
func (h *harness) logged(text string) bool {
	h.logs.mu.Lock()
	defer h.logs.mu.Unlock()
	return slices.ContainsFunc(h.logs.lines, func(l string) bool { return strings.Contains(l, text) })
}

// The scenarios listing gives the scenarios that load, each with its id,
// title, start, end, currency, briefing and objectives and nothing else:
// no event, no game master's notes, no seed, though few-days has each. A
// scenario that does not load is left out and logged; a folder without a
// scenario is no scenario. A playtest server lists its one scenario.
//
// @test-link [[rule_scenarios_listing]]
// @test-link [[api_http_server]]
func TestScenariosListing(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	h.addScenario("broken", "format: archgm/scenario\nversion: 1\nid: broken\n")
	h.addScenario("another", fewDaysAs(t, "another", `title: "Ten customers, one server, three days"`, `title: "Another"`))
	if err := os.MkdirAll(filepath.Join(h.root, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := h.request("GET", "/v1/scenarios", nil)
	if r.status != http.StatusOK {
		t.Fatalf("status %d: %s", r.status, r.body)
	}
	for _, secret := range []string{"events", "night-crash", "gm_notes", "The night crash teaches", "seed", "4242"} {
		if strings.Contains(string(r.body), secret) {
			t.Errorf("the listing sends %q: %s", secret, r.body)
		}
	}
	d := r.doc(t)
	list := d["scenarios"].([]any)
	if d["api"] != float64(1) || len(d) != 2 || len(list) != 2 {
		t.Fatalf("the listing: %v", d)
	}
	sc := list[1].(map[string]any)
	if list[0].(map[string]any)["id"] != "another" || sc["id"] != "few-days" || len(sc) != 9 ||
		sc["title"] != "Ten customers, one server, three days" || sc["start"] != "2027-01-04T00:00:00Z" ||
		sc["end"] != "2027-01-07T00:00:00Z" || sc["currency"] != "USD" ||
		!strings.HasPrefix(sc["briefing"].(string), "You run Ledgerly") {
		t.Fatalf("few-days: %v", sc)
	}
	objectives, _ := json.Marshal(sc["objectives"])
	if string(objectives) != `[{"index":0,"judged":"whole_game","kind":"survive","params":{}},{"floor":true,"index":1,"kind":"customer_count","of":10,"on":"2027-01-07T00:00:00Z","params":{"at_least":8}}]` {
		t.Fatalf("few-days's objectives: %s", objectives)
	}
	segments, _ := json.Marshal(sc["segments"])
	accounts, _ := json.Marshal(sc["accounts"])
	if string(segments) != `[{"customers_start":10,"id":"bakeries","kind":"self_serve","label":"Bakeries","utc_offset":"+01:00"}]` || string(accounts) != `[]` {
		t.Fatalf("few-days's segments %s, accounts %s", segments, accounts)
	}
	if !h.logged("does not load") {
		t.Fatalf("the broken scenario is not logged: %v", h.logs.lines)
	}

	p := newHarness(t, Config{Playtest: "few-days", MaxGames: 1}, nil)
	p.addScenario("another", fewDaysAs(t, "another"))
	list = p.ok(http.StatusOK, "GET", "/v1/scenarios", nil)["scenarios"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["id"] != "few-days" {
		t.Fatalf("the playtest server's listing: %v", list)
	}
}

// A game is created from a scenario id only: an unknown or path-like id is
// refused invalid_params with path scenario, on a playtest server too; a
// scenario that exists but does not load is the server's fault,
// internal_error, logged.
//
// @test-link [[rule_api_errors_have_stable_codes]]
// @test-link [[rule_scenarios_by_id_only]]
// @test-link [[api_http_server]]
func TestCreateRefusals(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	h.addScenario("broken", "format: archgm/scenario\nversion: 1\nid: broken\n")
	for _, id := range []string{"nothing", "../few-days", "few-days/scenario.yaml", "/etc/passwd", "Few-Days"} {
		h.refused(http.StatusBadRequest, "invalid_params", "scenario", "POST", "/v1/games", map[string]any{"scenario": id})
	}
	h.refused(http.StatusInternalServerError, "internal_error", "", "POST", "/v1/games", map[string]any{"scenario": "broken"})
	if !h.logged("internal error") {
		t.Fatalf("the failed load is not logged: %v", h.logs.lines)
	}
	p := newHarness(t, Config{Playtest: "few-days", MaxGames: 2}, nil)
	for _, id := range []string{"nothing", "../few-days", "/etc/passwd"} {
		p.refused(http.StatusBadRequest, "invalid_params", "scenario", "POST", "/v1/games", map[string]any{"scenario": id})
	}
}

// The games listing gives each game's creation time, which orders the
// games as they were created.
//
// @test-link [[rule_games_listing_fields]]
// @test-link [[api_http_server]]
func TestGamesListingCreated(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	ids := []string{h.create(), h.create(), h.create()}
	var last time.Time
	for i, e := range h.ok(http.StatusOK, "GET", "/v1/games", nil)["games"].([]any) {
		g := e.(map[string]any)
		created, err := time.Parse(time.RFC3339Nano, g["created"].(string))
		if err != nil || g["id"] != ids[i] || !created.After(last) || time.Since(created) > time.Minute {
			t.Fatalf("game %d: %v (%v)", i, g, err)
		}
		last = created
	}
}

// Each business observable has its history through the route: customers
// in total and per segment, MRR, cash and unbilled hosting, one sample per
// minute.
//
// @test-link [[rule_business_observables_history]]
// @test-link [[api_http_server]]
func TestBusinessObservablesHistory(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	id := h.create()
	h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", nil)
	h.ok(http.StatusOK, "PUT", "/v1/games/"+id+"/speed", map[string]any{"speed": 10000})
	h.settled(id, func(d map[string]any) bool { return d["tick"].(float64) >= 180 })
	h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/leave", nil)
	for name, unit := range map[string]string{"customers": "count", "bakeries.customers": "count", "mrr": "money", "cash": "money", "unbilled": "money"} {
		d := h.ok(http.StatusOK, "GET", "/v1/games/"+id+"/history/"+name, nil)
		samples := d["samples"].([]any)
		if d["observable"] != name || d["unit"] != unit || len(samples) < 3 {
			t.Fatalf("%s: %v", name, d)
		}
		for k, s := range samples[:3] {
			smp := s.(map[string]any)
			if want := time.Date(2027, 1, 4, 0, k, 0, 0, time.UTC).Format(time.RFC3339); smp["time"] != want || smp["value"] == nil {
				t.Errorf("%s: sample %d %v, want at %s", name, k, smp, want)
			}
		}
	}
}

// fewDaysSession is a session of few-days with edits, read as the server
// reads it.
func fewDaysSession(t *testing.T, edits ...string) *session.Session {
	t.Helper()
	sc, err := scenario.Load(registries(t), []byte(fewDaysAs(t, "few-days", edits...)), scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(registries(t), sc)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// A client reading the journals as the game runs, which loses some reads
// (a reconnection) and re-reads each journal since the tick of the last
// entry it holds, dropping by n the entries it already has, ends up with
// exactly the journals' entries; the entries of each journal carry n
// running 1, 2, 3.
//
// @test-link [[rule_journals_resume_exactly]]
// @test-link [[req_http_api]]
// @test-link [[api_http_server]]
func TestJournalsResumeExactly(t *testing.T) {
	// Over the 1st of a month, so that the ledger books its billing.
	s := fewDaysSession(t, `start: "2027-01-04T00:00:00Z"`, `start: "2027-01-31T00:00:00Z"`,
		`end:   "2027-01-07T00:00:00Z"`, `end:   "2027-02-02T00:00:00Z"`, noEvents)
	if _, err := s.AlertSet("busy", "app.cpu>5"); err != nil {
		t.Fatal(err)
	}
	type entry struct {
		n    int
		tick int64
		doc  string
	}
	type journal struct {
		name string
		read func(since int64) []entry
		held []entry
	}
	entries := func(list any) []entry {
		data, err := json.Marshal(list)
		if err != nil {
			t.Fatal(err)
		}
		var raw []map[string]any
		if err := json.Unmarshal(data, &raw); err != nil {
			t.Fatal(err)
		}
		out := []entry{}
		for _, r := range raw {
			doc, _ := json.Marshal(r)
			out = append(out, entry{n: int(r["n"].(float64)), tick: int64(r["tick"].(float64)), doc: string(doc)})
		}
		return out
	}
	journals := []*journal{
		{name: "notices", read: func(since int64) []entry { return entries(Notices(s, TimelineOf(s), since).Notices) }},
		{name: "ledger", read: func(since int64) []entry { return entries(Ledger(s, TimelineOf(s), since).Ledger) }},
		{name: "alert log", read: func(since int64) []entry { return entries(AlertLog(s, TimelineOf(s), since).AlertLog) }},
	}
	for k := range 60 {
		if _, err := s.Step(int64(1+k*k*37)%7200+1, false); err != nil {
			t.Fatal(err)
		}
		if k%7 == 3 {
			continue // the connection is lost: no read
		}
		for _, j := range journals {
			since := int64(0)
			if len(j.held) > 0 {
				since = j.held[len(j.held)-1].tick
			}
			for _, e := range j.read(since) {
				if e.tick < since {
					t.Fatalf("%s: read since %d gives %+v", j.name, since, e)
				}
				if len(j.held) == 0 || e.n > j.held[len(j.held)-1].n {
					j.held = append(j.held, e)
				}
			}
		}
	}
	for _, j := range journals {
		all := j.read(0)
		if len(all) == 0 {
			t.Fatalf("%s: empty", j.name)
		}
		for i, e := range all {
			if e.n != i+1 {
				t.Fatalf("%s: entry %d has n %d", j.name, i, e.n)
			}
		}
		// The last reads were made before the last steps: compare what the
		// client held with the journal up to its last entry.
		if !slices.Equal(j.held, all[:len(j.held)]) {
			t.Fatalf("%s: the client holds %d entries, not the journal's first ones", j.name, len(j.held))
		}
		if len(j.held) < len(all)/2 {
			t.Fatalf("%s: the client holds only %d of %d entries", j.name, len(j.held), len(all))
		}
	}
}

// The alerts listing gives per rule its id, condition, the condition's
// observable, operator and value, its alert's state, whether it is
// acknowledged, the observed value and since when; and the limit, 32.
//
// @test-link [[rule_alerts_listing_fields]]
// @test-link [[api_http_server]]
func TestAlertsListingFields(t *testing.T) {
	s := fewDaysSession(t, noEvents)
	if _, err := s.Step(120, false); err != nil {
		t.Fatal(err)
	}
	for _, r := range [][2]string{{"few", "customers<100"}, {"rich", "cash>1000000.00"}, {"app-gone", "app.cpu=nodata"}} {
		if _, err := s.AlertSet(r[0], r[1]); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Step(120, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AlertAck("few"); err != nil {
		t.Fatal(err)
	}
	ackedAt := s.Tick()
	if _, err := s.Step(60, false); err != nil {
		t.Fatal(err)
	}
	d := Alerts(s, view.Player)
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	rules := doc["alerts"].([]any)
	if doc["limit"] != float64(32) || len(doc) != 4 || len(rules) != 3 {
		t.Fatalf("the listing: %s", data)
	}
	at := func(tick int64) string { return TimelineOf(s).At(tick) }
	cash := s.State(view.Player).Cash
	want := []map[string]any{
		{"rule": "few", "condition": "customers<100", "observable": "customers", "op": "<", "value": "100",
			"state": "acknowledged", "acknowledged": true, "observed": float64(10), "since": at(ackedAt)},
		{"rule": "rich", "condition": "cash>1000000.00", "observable": "cash", "op": ">", "value": "1000000.00",
			"state": "resolved", "acknowledged": false, "observed": cash, "since": at(120)},
		{"rule": "app-gone", "condition": "app.cpu=nodata", "observable": "app.cpu", "op": "=nodata", "value": nil,
			"state": "resolved", "acknowledged": false, "since": at(120)},
	}
	for i, w := range want {
		got := rules[i].(map[string]any)
		if len(got) != 9 {
			t.Errorf("rule %d has %d fields: %v", i, len(got), got)
		}
		for k, v := range w {
			if got[k] != v {
				t.Errorf("rule %s: %s is %v, want %v", w["rule"], k, got[k], v)
			}
		}
	}
	if o, isNumber := rules[2].(map[string]any)["observed"].(float64); !isNumber || o < 0 || o > 100 {
		t.Errorf("app-gone's observed value: %v", rules[2].(map[string]any)["observed"])
	}
}

// A body field the request may not carry is refused invalid_request with
// the field as its path; a body that is not JSON names no path.
//
// @test-link [[rule_api_errors_have_stable_codes]]
// @test-link [[rule_request_inputs_bounded]]
// @test-link [[api_http_server]]
func TestUnknownBodyFieldNamed(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	h.refused(http.StatusBadRequest, "invalid_request", "path", "POST", "/v1/games", `{"scenario": "few-days", "path": "/etc"}`)
	id := h.create()
	h.refused(http.StatusBadRequest, "invalid_request", "pause", "PUT", "/v1/games/"+id+"/speed", `{"speed": 10, "pause": true}`)
	h.refused(http.StatusBadRequest, "invalid_request", "lease_id", "POST", "/v1/games/"+id+"/join", `{"lease_id": "x"}`)
	h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", nil)
	h.refused(http.StatusBadRequest, "invalid_request", "severity", "POST", "/v1/games/"+id+"/alerts",
		`{"rule": "few", "condition": "customers<9", "severity": "high"}`)
	h.refused(http.StatusBadRequest, "invalid_request", "box", "POST", "/v1/games/"+id+"/actions",
		`{"kind": "restart", "target": "app", "box": "app"}`)
	for _, body := range []string{`{"scenario"`, `not json`, `{"scenario": "few-days"} {}`} {
		r := h.request("POST", "/v1/games", body)
		if d := r.doc(t); r.status != http.StatusBadRequest || d["code"] != "invalid_request" || d["path"] != nil {
			t.Fatalf("%s: %d %s", body, r.status, r.body)
		}
	}
}

// A run until an instant at or after the game's end is accepted, in any
// UTC offset, and the run stops at the end with the reason ended; one at
// or before the game's time is refused invalid_params with path until.
//
// @test-link [[rule_run_until_bound]]
// @test-link [[api_http_server]]
func TestRunUntilTheEnd(t *testing.T) {
	for _, until := range []string{"2027-01-04T01:00:00Z", "2027-01-04T02:00:00+01:00", "2030-01-01T00:00:00Z"} {
		h := newHarness(t, Config{}, nil)
		h.addScenario("short", fewDaysAs(t, "short", `end:   "2027-01-07T00:00:00Z"`, `end:   "2027-01-04T01:00:00Z"`, noEvents))
		id := h.ok(http.StatusCreated, "POST", "/v1/games", map[string]any{"scenario": "short"})["id"].(string)
		h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", nil)
		h.refused(http.StatusBadRequest, "invalid_params", "until", "PUT", "/v1/games/"+id+"/speed",
			map[string]any{"speed": "max", "until": "2027-01-04T00:00:00Z"})
		h.refused(http.StatusBadRequest, "invalid_params", "until", "PUT", "/v1/games/"+id+"/speed",
			map[string]any{"speed": "max", "until": "2027-01-03T23:00:00Z"})
		h.ok(http.StatusOK, "PUT", "/v1/games/"+id+"/speed", map[string]any{"speed": "max", "until": until})
		var w map[string]any
		for range 50 {
			if w = h.ok(http.StatusOK, "GET", "/v1/games/"+id+"/wait?timeout=10s", nil); w["reason"] == "ended" {
				break
			}
		}
		if w["reason"] != "ended" || w["status"] != "ended" || w["tick"] != float64(3600) {
			t.Fatalf("until %s: the wait: %v", until, w)
		}
		log, err := os.ReadFile(filepath.Join(h.data, "games", id+".live.ndjson"))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(log)), "\n")
		var end map[string]any
		if err := json.Unmarshal([]byte(lines[len(lines)-1]), &end); err != nil || end["event"] != "end" || end["reason"] != "ended" {
			t.Fatalf("until %s: the live log ends with %s", until, lines[len(lines)-1])
		}
	}
}

// A scenario with a hardware block lists its sites, each with its travel,
// remote hands and contractor, and where the player starts: ui-hardware's
// office, with remote hands, and shared colo, with its contractor only, the
// player elsewhere (null), then on the office.
//
// @test-link [[rule_scenarios_listing]]
// @test-link [[specification_v04_view_documents]]
func TestScenariosListingSites(t *testing.T) {
	set := registries(t)
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile("../../testdata/scenarios/ui/ui-hardware/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	sites := `"sites":[{"id":"office","label":"The office","kind":"office","travel":{"time":2400,"cost":"6.00"},` +
		`"remote_hands":{"cost":"60.00"},"contractor":{"cost":"90.00"}},{"id":"colo","label":"The colo","kind":"shared",` +
		`"travel":{"time":7200,"cost":"20.00"},"remote_hands":null,"contractor":{"cost":"120.00"}}],"player_at":`
	for _, c := range []struct{ edit, at string }{{"", "null"}, {"  player_at: office\n", `"office"`}} {
		text := strings.Replace(string(data), "hardware:\n  models:\n", "hardware:\n"+c.edit+"  models:\n", 1)
		sc, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: cat})
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(ScenarioEntryOf(sc))
		if !strings.HasSuffix(string(b), sites+c.at+"}") {
			t.Errorf("ui-hardware's entry ends %s, want %s%s}", b[max(0, len(b)-400):], sites, c.at)
		}
	}
}
