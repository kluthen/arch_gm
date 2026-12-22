package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
)

// The fixture scenario, three game days: the idle run loses; a restart
// after the day crash wins; a restart just before the night crash makes it
// fire without effect.
const fixtureScenario = "testdata/scenarios/few-days/scenario.yaml"

// The fixture's ticks.
const (
	dodgeTick = 93590  // restart the app ten seconds before the night crash
	fixTick   = 126887 // restart the app a minute after the day crash
	midTick   = 100000 // a tick mid-game, after the night crash
)

func registries(t *testing.T) *registry.Set {
	t.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	return set
}

// played holds the fixture's games already played, by play's arguments.
var played = map[string]*save.Document{}

// play plays the fixture on the author path: the app restarted at each of
// restarts, then stepped to tick until, or to its end when until is 0, or
// left at tick 0 when until is negative; the save is the one a server
// would write there.
func play(t *testing.T, restarts []int64, until int64) *save.Document {
	t.Helper()
	key := fmt.Sprint(restarts, until)
	if d, ok := played[key]; ok {
		return d
	}
	set := registries(t)
	sc, err := scenario.LoadFile(set, nil, fixtureScenario)
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range restarts {
		if _, err := s.Step(r-s.Tick(), false); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Act("restart", "app", nil); err != nil {
			t.Fatal(err)
		}
	}
	for !s.Ended() && (until == 0 || s.Tick() < until) {
		n := int64(86400)
		if until != 0 {
			n = min(n, until-s.Tick())
		}
		if _, err := s.Step(n, false); err != nil {
			t.Fatal(err)
		}
	}
	played[key] = s.Save()
	return played[key]
}

// The fixture's games.
func lostGame(t *testing.T) *save.Document    { return play(t, nil, 0) }
func wonGame(t *testing.T) *save.Document     { return play(t, []int64{fixTick}, 0) }
func dodgingWin(t *testing.T) *save.Document  { return play(t, []int64{dodgeTick, fixTick}, 0) }
func dodgingLoss(t *testing.T) *save.Document { return play(t, []int64{dodgeTick}, 0) }
func midGame(t *testing.T) *save.Document     { return play(t, nil, midTick) }
func neverJoined(t *testing.T) *save.Document { return play(t, nil, -1) }
func ended(t *testing.T, d *save.Document) *save.Document {
	t.Helper()
	if d.Status != save.StatusEnded {
		t.Fatalf("the fixture's game is %s at tick %d, not ended", d.Status, d.Tick)
	}
	return d
}

// logLine is a live log line, at seconds after a fixed real time.
func logLine(event string, tick int64, seconds float64, status, target, reason string) live.LogLine {
	at := time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC).Add(time.Duration(seconds * float64(time.Second)))
	return live.LogLine{Event: event, Tick: tick, RealTime: at.Format(live.LogTimeLayout),
		Status: status, Target: target, Reason: reason}
}

// playedLog is a live log of a game joined at x1, its later lines left
// out.
func playedLog() []live.LogLine {
	return []live.LogLine{logLine(live.LogJoin, 0, 0, "running", "1", "join")}
}

// game is a game's files, its id the fixture's n-th.
func game(n int, d *save.Document, log []live.LogLine) GameFiles {
	return GameFiles{ID: "few-days-" + string(rune('0'+n)), Save: d, Log: log}
}

func summarize(t *testing.T, in SummaryInput) *Summary {
	t.Helper()
	in.Scenario, in.TimeLimit = "few-days", 3*time.Hour
	sum, err := Summarize(registries(t), in)
	if err != nil {
		t.Fatal(err)
	}
	return sum
}

func str(p *string) string {
	if p == nil {
		return "null"
	}
	return *p
}

// A win in any game gives viable; the first game is reported apart.
//
// @test-link [[rule_playtest_verdict]]
// @test-link [[entity_playtest_summary]]
// @test-link [[rule_playtest_summary_from_saves]]
func TestWinInAnyGameIsViable(t *testing.T) {
	lost, won := ended(t, lostGame(t)), ended(t, wonGame(t))
	sum := summarize(t, SummaryInput{GamesAllowed: 5, Games: []GameFiles{
		game(1, lost, playedLog()), game(2, lost, playedLog()), game(3, won, playedLog())}})
	if sum.Verdict != VerdictViable {
		t.Errorf("verdict %s, want viable", sum.Verdict)
	}
	if sum.FirstGame == nil || str(sum.FirstGame.Outcome) != "lost" || str(sum.FirstGame.Reason) != "objective_failed:1" {
		t.Errorf("first game %+v, want lost, objective_failed:1", sum.FirstGame)
	}
	if want := (&Reference{N: 3}); !reflect.DeepEqual(sum.ReferenceSolution, want) {
		t.Errorf("reference solution %+v, want %+v", sum.ReferenceSolution, want)
	}
	g := sum.Games[2]
	if g.N != 3 || g.ID != "few-days-3" || str(g.Outcome) != "won" || str(g.Reason) != "end" || g.Result == nil ||
		g.Result.Outcome != "won" || !g.Played || g.LeftMidGame || g.CutByLimit {
		t.Errorf("game 3: %+v", g)
	}
	if sum.API != 1 || sum.Scenario != "few-days" || sum.GamesAllowed != 5 || sum.TimeLimit != "3h" || sum.CutByLimit {
		t.Errorf("summary's header: %+v", sum)
	}
}

// Every allowed game played out and lost gives not viable; one game short
// of the allowed games does not.
//
// @test-link [[rule_playtest_verdict]]
// @test-link [[entity_playtest_summary]]
func TestEveryGameLostIsNotViable(t *testing.T) {
	lost := ended(t, lostGame(t))
	games := []GameFiles{game(1, lost, playedLog()), game(2, lost, playedLog()), game(3, lost, playedLog())}
	if sum := summarize(t, SummaryInput{GamesAllowed: 3, Games: games}); sum.Verdict != VerdictNotViable || sum.ReferenceSolution != nil {
		t.Errorf("three of three lost: verdict %s, reference %+v; want not_viable, none", sum.Verdict, sum.ReferenceSolution)
	}
	if sum := summarize(t, SummaryInput{GamesAllowed: 4, Games: games}); sum.Verdict != VerdictInconclusive || sum.CutByLimit {
		t.Errorf("three of four lost, the session ended: verdict %s, cut %v; want inconclusive, not cut", sum.Verdict, sum.CutByLimit)
	}
}

// No win with a game cut by the limit gives inconclusive, the playtest and
// the game cut by the limit.
//
// @test-link [[rule_playtest_verdict]]
// @test-link [[entity_playtest_summary]]
// @test-link [[rule_playtest_summary_from_saves]]
func TestCutByTheLimitIsInconclusive(t *testing.T) {
	cutLog := []live.LogLine{
		logLine(live.LogJoin, 0, 0, "running", "1", "join"),
		logLine(live.LogSpeed, 60, 60, "running", "1000", "player"),
		logLine(live.LogLeave, midTick, 160, "stopped", "1", "shutdown"),
	}
	sum := summarize(t, SummaryInput{GamesAllowed: 3, CutByLimit: true, Games: []GameFiles{
		game(1, ended(t, lostGame(t)), playedLog()), game(2, midGame(t), cutLog)}})
	if sum.Verdict != VerdictInconclusive || !sum.CutByLimit {
		t.Errorf("verdict %s, cut %v; want inconclusive, cut by the limit", sum.Verdict, sum.CutByLimit)
	}
	g := sum.Games[1]
	if g.Outcome != nil || g.Reason != nil || g.Result != nil || !g.Played || !g.CutByLimit || g.LeftMidGame {
		t.Errorf("game 2: %+v; want no outcome, played, cut by the limit, not left", g)
	}
	if g1 := sum.Games[0]; g1.CutByLimit || g1.LeftMidGame {
		t.Errorf("game 1, ended: %+v; neither cut nor left", g1)
	}
}

// No win, the session ended before the time limit with games left
// unplayed or unfinished, gives inconclusive, not cut by the limit (spec
// D145); the game left mid-game is recorded.
//
// @test-link [[rule_playtest_verdict]]
// @test-link [[entity_playtest_summary]]
// @test-link [[rule_playtest_summary_from_saves]]
func TestSessionEndedEarlyIsInconclusive(t *testing.T) {
	leftLog := []live.LogLine{
		logLine(live.LogJoin, 0, 0, "running", "1", "join"),
		logLine(live.LogLeave, midTick, 30, "stopped", "1", "leave"),
	}
	sum := summarize(t, SummaryInput{GamesAllowed: 3, Games: []GameFiles{
		game(1, ended(t, lostGame(t)), playedLog()), game(2, midGame(t), leftLog)}})
	if sum.Verdict != VerdictInconclusive || sum.CutByLimit {
		t.Errorf("verdict %s, cut %v; want inconclusive, not cut by the limit", sum.Verdict, sum.CutByLimit)
	}
	if g := sum.Games[1]; g.Outcome != nil || !g.Played || !g.LeftMidGame || g.CutByLimit {
		t.Errorf("game 2: %+v; want no outcome, played, left mid-game, not cut", g)
	}
}

// A game created and never joined (a save at tick 0, no live log line)
// counts as created, not played, and is neither left nor won.
//
// @test-link [[entity_playtest_summary]]
// @test-link [[rule_playtest_summary_from_saves]]
func TestGameNeverJoined(t *testing.T) {
	sum := summarize(t, SummaryInput{GamesAllowed: 3, Games: []GameFiles{
		game(1, ended(t, lostGame(t)), playedLog()), game(2, neverJoined(t), nil)}})
	g := sum.Games[1]
	if len(sum.Games) != 2 || g.Played || g.LeftMidGame || g.CutByLimit || g.Outcome != nil || len(g.Events) != 0 || g.RealTime != 0 {
		t.Errorf("game 2, never joined: %+v", g)
	}
	if sum.Verdict != VerdictInconclusive {
		t.Errorf("verdict %s, want inconclusive", sum.Verdict)
	}
}

// An event without effect after the first game is dodged; the same in the
// first game is not.
//
// @test-link [[rule_dodged_event_flagged]]
// @test-link [[entity_playtest_summary]]
func TestDodgedEvent(t *testing.T) {
	d := ended(t, dodgingLoss(t))
	sum := summarize(t, SummaryInput{GamesAllowed: 3, Games: []GameFiles{
		game(1, d, playedLog()), game(2, d, playedLog())}})
	want := func(dodged bool) []Event {
		return []Event{
			{Kind: "crash", ID: "night-crash", Tick: 93600, Time: "2027-01-05T02:00:00Z", Effect: false, Dodged: dodged},
			{Kind: "crash", ID: "day-crash", Tick: 126827, Time: "2027-01-05T11:13:47Z", Effect: true, Dodged: false},
		}
	}
	if got := sum.Games[0].Events; !reflect.DeepEqual(got, want(false)) {
		t.Errorf("game 1's events:\n got %+v\nwant %+v", got, want(false))
	}
	if got := sum.Games[1].Events; !reflect.DeepEqual(got, want(true)) {
		t.Errorf("game 2's events:\n got %+v\nwant %+v", got, want(true))
	}
}

// The reference solution is the first win without a dodge, else the first
// win, flagged.
//
// @test-link [[rule_reference_solution_choice]]
// @test-link [[entity_playtest_summary]]
func TestReferenceSolution(t *testing.T) {
	lost, dodging, clean := ended(t, lostGame(t)), ended(t, dodgingWin(t)), ended(t, wonGame(t))
	games := []GameFiles{game(1, lost, playedLog()), game(2, dodging, playedLog()), game(3, lost, playedLog()), game(4, clean, playedLog())}
	sum := summarize(t, SummaryInput{GamesAllowed: 5, Games: games})
	if want := (&Reference{N: 4}); !reflect.DeepEqual(sum.ReferenceSolution, want) {
		t.Errorf("a dodging win in game 2, a clean win in game 4: %+v, want %+v", sum.ReferenceSolution, want)
	}
	sum = summarize(t, SummaryInput{GamesAllowed: 5, Games: games[:3]})
	if want := (&Reference{N: 2, Flagged: true}); !reflect.DeepEqual(sum.ReferenceSolution, want) || sum.Verdict != VerdictViable {
		t.Errorf("only a dodging win, in game 2: %+v, %s; want %+v, viable", sum.ReferenceSolution, sum.Verdict, want)
	}
	// A win in game 1 without effect is no dodge.
	sum = summarize(t, SummaryInput{GamesAllowed: 5, Games: []GameFiles{game(1, dodging, playedLog())}})
	if want := (&Reference{N: 1}); !reflect.DeepEqual(sum.ReferenceSolution, want) {
		t.Errorf("game 1's win, an event without effect: %+v, want %+v", sum.ReferenceSolution, want)
	}
}

// The real time sums the live log's spans from a join to the next leave,
// and the speeds the time at each target speed; a span still open at the
// last line counts nothing.
//
// @test-link [[entity_playtest_summary]]
// @test-link [[rule_live_log_beside_save]]
func TestRealTimeAndSpeeds(t *testing.T) {
	log := []live.LogLine{
		logLine(live.LogJoin, 0, 0, "running", "1", "join"),
		logLine(live.LogSpeed, 10, 10, "running", "10", "player"),
		logLine(live.LogLeave, 310, 40, "stopped", "1", "leave"),
		logLine(live.LogJoin, 310, 100, "running", "1", "join"),
		logLine(live.LogSpeed, 311, 101, "running", "max", "player"),
		logLine(live.LogSpeed, 20000, 103.5, "running", "1", "until_reached"),
		logLine(live.LogSpeed, 20000, 104, "running", "1", "alert"),
		logLine(live.LogLeave, 20006, 110.25, "stopped", "1", "shutdown"),
	}
	sum := summarize(t, SummaryInput{GamesAllowed: 3, Games: []GameFiles{game(1, midGame(t), log)}})
	g := sum.Games[0]
	if g.RealTime != 50.25 {
		t.Errorf("real time %v, want 50.25", g.RealTime)
	}
	if want := (Speeds{X1: 17.75, X10: 30, Max: 2.5}); g.Speeds != want {
		t.Errorf("speeds %+v, want %+v", g.Speeds, want)
	}
	if g, _ := Summarize(registries(t), SummaryInput{Games: []GameFiles{game(1, midGame(t), []live.LogLine{
		logLine(live.LogJoin, 0, 0, "running", "x2", "join"), logLine(live.LogLeave, 1, 1, "stopped", "1", "leave")})}}); g != nil {
		t.Errorf("a live log naming no speed was read: %+v", g)
	}
}

// A game played to its end: the end line closes the last running span,
// which counts in the real time and the speeds.
//
// @test-link [[entity_playtest_summary]]
// @test-link [[rule_live_log_beside_save]]
func TestEndLineClosesTheLastSpan(t *testing.T) {
	log := []live.LogLine{
		logLine(live.LogJoin, 0, 0, "running", "1", "join"),
		logLine(live.LogSpeed, 5, 5, "running", "1000", "player"),
		logLine(live.LogEnd, 259200, 65.5, "ended", "1", "ended"),
	}
	sum := summarize(t, SummaryInput{GamesAllowed: 3, Games: []GameFiles{game(1, ended(t, lostGame(t)), log)}})
	g := sum.Games[0]
	if g.RealTime != 65.5 {
		t.Errorf("real time %v, want 65.5", g.RealTime)
	}
	if want := (Speeds{X1: 5, X1000: 60.5}); g.Speeds != want {
		t.Errorf("speeds %+v, want %+v", g.Speeds, want)
	}
}

// The document's keys, in order, and its nulls.
//
// @test-link [[entity_playtest_summary]]
// @test-link [[rule_playtest_records_its_cost]]
// @test-link [[req_playtest]]
func TestSummaryDocument(t *testing.T) {
	sum := summarize(t, SummaryInput{GamesAllowed: 3, Games: []GameFiles{game(1, neverJoined(t), nil)}})
	data, err := json.Marshal(sum)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`{"api":1,"scenario":"few-days","games_allowed":3,"time_limit":"3h","cut_by_limit":false,"cost_usd":null,"verdict":"inconclusive",` +
			`"first_game":{"outcome":null,"reason":null},"reference_solution":null,"games":[`,
		`{"n":1,"id":"few-days-1","outcome":null,"reason":null,"result":null,"played":false,"left_mid_game":false,` +
			`"cut_by_limit":false,"events":[],"real_time":0,"speeds":{"1":0,"10":0,"100":0,"1000":0,"10000":0,"max":0}}`,
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("summary.json lacks %s:\n%s", want, data)
		}
	}
	cost := json.Number("0.4213370000000001")
	if data, err := json.Marshal(summarize(t, SummaryInput{CostUSD: &cost})); err != nil || !strings.Contains(string(data), `"cost_usd":0.4213370000000001,`) {
		t.Errorf("summary.json with a cost: %s (%v)", data, err)
	}
	for d, want := range map[time.Duration]string{0: "0s", 90 * time.Second: "1m30s", 3 * time.Hour: "3h", 26*time.Hour + time.Second: "1d2h1s"} {
		if got := formatDuration(d); got != want {
			t.Errorf("formatDuration(%v) = %q, want %q", d, got, want)
		}
	}
}

// ReadGames reads a data directory's saves in creation order, by n, each
// with its live log, none when it has none.
//
// @test-link [[specification_server_data_directory]]
// @test-link [[rule_live_log_beside_save]]
func TestReadGames(t *testing.T) {
	data := t.TempDir()
	if err := os.MkdirAll(live.GamesDir(data), 0o755); err != nil {
		t.Fatal(err)
	}
	doc := neverJoined(t)
	for _, id := range []string{"few-days-10", "few-days-2", "few-days-1"} {
		if err := save.WriteFile(live.SavePath(data, id), doc); err != nil {
			t.Fatal(err)
		}
	}
	line, _ := json.Marshal(playedLog()[0])
	if err := os.WriteFile(live.LogPath(data, "few-days-2"), append(append(line, '\n'), append(line, '\n')...), 0o644); err != nil {
		t.Fatal(err)
	}
	games, err := ReadGames(data)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, g := range games {
		ids = append(ids, g.ID)
	}
	if want := []string{"few-days-1", "few-days-2", "few-days-10"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("games %v, want %v", ids, want)
	}
	if len(games) == 3 && (len(games[0].Log) != 0 || len(games[1].Log) != 2 || games[1].Log[0] != playedLog()[0]) {
		t.Errorf("live logs: %+v", games)
	}
	if err := os.WriteFile(live.LogPath(data, "few-days-1"), []byte(`{"event":"join","extra":1}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadGames(data); err == nil {
		t.Errorf("a live log line with an unknown field was read")
	}
	if _, err := ReadGames(filepath.Join(data, "none")); err != nil {
		t.Errorf("a data directory with no games: %v", err)
	}
}
