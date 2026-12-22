package main

// @spec-link [[rule_playtest_records_its_cost]]
// @spec-link [[rule_live_log_beside_save]]

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

// SummaryAPI is summary.json's api version.
const SummaryAPI = 1

// The verdicts.
const (
	VerdictViable       = "viable"
	VerdictNotViable    = "not_viable"
	VerdictInconclusive = "inconclusive"
)

// The outcomes a game's result names.
const (
	outcomeWon  = "won"
	outcomeLost = "lost"
)

// Summary is summary.json: a playtest's outcome, computed from the games'
// saves and live logs, the number of games allowed and whether the launcher
// ended the session at the time limit; nothing the agent wrote. Beside the
// outcome, it records the session's cost as Claude Code reported it.
// @spec-link [[entity_playtest_summary]]
type Summary struct {
	API          int    `json:"api"`
	Scenario     string `json:"scenario"`
	GamesAllowed int    `json:"games_allowed"`
	TimeLimit    string `json:"time_limit"`
	CutByLimit   bool   `json:"cut_by_limit"`
	// CostUSD is the session's cost as Claude Code reported it, its
	// closing record's total_cost_usd as written; null when none came back.
	// It sits beside the outcome and takes no part in it (spec D179).
	CostUSD           *json.Number `json:"cost_usd"`
	Verdict           string       `json:"verdict"`
	FirstGame         *FirstGame   `json:"first_game"`
	ReferenceSolution *Reference   `json:"reference_solution"`
	Games             []Game       `json:"games"`
}

// FirstGame is game 1's outcome, reported apart: it was played blind.
type FirstGame struct {
	Outcome *string `json:"outcome"`
	Reason  *string `json:"reason"`
}

// Reference is the reference solution: the first won game with no dodged
// event, unflagged; else the first won game, flagged.
type Reference struct {
	N       int  `json:"n"`
	Flagged bool `json:"flagged"`
}

// Game is one game the server created, numbered n from 1 in creation
// order.
type Game struct {
	N  int    `json:"n"`
	ID string `json:"id"`
	// Outcome and Reason are the result's, for an ended game; null
	// otherwise.
	Outcome *string `json:"outcome"`
	Reason  *string `json:"reason"`
	// Result is the end-of-game result in the player view; null for a
	// game not ended.
	Result *view.Result `json:"result"`
	// Played is false for a game created and never joined: a save at
	// tick 0 and no live log line.
	Played bool `json:"played"`
	// LeftMidGame is a played game that did not end, the session having
	// ended before it did, not at the time limit.
	LeftMidGame bool `json:"left_mid_game"`
	// CutByLimit is a game that did not end, the launcher having ended the
	// session at the time limit.
	CutByLimit bool    `json:"cut_by_limit"`
	Events     []Event `json:"events"`
	// RealTime is the real seconds the game was running, summed over its
	// live log's spans from a join to the next leave.
	RealTime float64 `json:"real_time"`
	Speeds   Speeds  `json:"speeds"`
}

// Event is a scenario event that fired in a game.
type Event struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Tick int64  `json:"tick"`
	// Time is the instant it fired at, RFC 3339 UTC.
	Time   string `json:"time"`
	Effect bool   `json:"effect"`
	// Dodged is an event that fired without effect in a game after the
	// first.
	Dodged bool `json:"dodged"`
}

// Speeds is the real seconds a game spent at each target speed.
type Speeds struct {
	X1     float64 `json:"1"`
	X10    float64 `json:"10"`
	X100   float64 `json:"100"`
	X1000  float64 `json:"1000"`
	X10000 float64 `json:"10000"`
	Max    float64 `json:"max"`
}

// at is the counter of target speed name, nil for a name no speed has.
func (s *Speeds) at(name string) *float64 {
	switch name {
	case "1":
		return &s.X1
	case "10":
		return &s.X10
	case "100":
		return &s.X100
	case "1000":
		return &s.X1000
	case "10000":
		return &s.X10000
	case "max":
		return &s.Max
	}
	return nil
}

// GameFiles is one game's files as the server left them.
type GameFiles struct {
	ID   string
	Save *save.Document
	Log  []live.LogLine
}

// SummaryInput is what the summary is a function of.
type SummaryInput struct {
	Scenario     string
	GamesAllowed int
	TimeLimit    time.Duration
	// CutByLimit is the launcher having ended the session at the time
	// limit.
	CutByLimit bool
	// CostUSD is the session's reported cost, nil when none came back.
	CostUSD *json.Number
	// Games are the server's games in creation order.
	Games []GameFiles
}

// Summarize computes the summary: each save replayed once, through the
// session's replay with its checkpoints verified, its events read from
// that replay.
// @spec-link [[entity_playtest_summary]]
// @spec-link [[rule_playtest_summary_from_saves]]
// @spec-link [[rule_playtest_verdict]]
func Summarize(set *registry.Set, in SummaryInput) (*Summary, error) {
	sum := &Summary{API: SummaryAPI, Scenario: in.Scenario, GamesAllowed: in.GamesAllowed,
		TimeLimit: formatDuration(in.TimeLimit), CutByLimit: in.CutByLimit, CostUSD: in.CostUSD, Games: []Game{}}
	lost := 0
	for i, f := range in.Games {
		g, err := summarizeGame(set, i+1, f, in.CutByLimit)
		if err != nil {
			return nil, fmt.Errorf("game %d (%s): %w", i+1, f.ID, err)
		}
		if is(g.Outcome, outcomeLost) {
			lost++
		}
		sum.Games = append(sum.Games, g)
	}
	sum.ReferenceSolution = reference(sum.Games)
	switch {
	case sum.ReferenceSolution != nil:
		sum.Verdict = VerdictViable
	case in.GamesAllowed > 0 && len(sum.Games) == in.GamesAllowed && lost == in.GamesAllowed:
		sum.Verdict = VerdictNotViable
	default:
		sum.Verdict = VerdictInconclusive
	}
	if len(sum.Games) > 0 {
		sum.FirstGame = &FirstGame{Outcome: sum.Games[0].Outcome, Reason: sum.Games[0].Reason}
	}
	return sum, nil
}

// reference is the reference solution among games: the first won game
// with no dodged event, unflagged; else the first won game, flagged; nil
// with no win.
// @spec-link [[rule_reference_solution_choice]]
func reference(games []Game) *Reference {
	var first *Reference
	for _, g := range games {
		if !is(g.Outcome, outcomeWon) {
			continue
		}
		if !dodged(g) {
			return &Reference{N: g.N}
		}
		if first == nil {
			first = &Reference{N: g.N, Flagged: true}
		}
	}
	return first
}

// is reports whether outcome is set and is want.
func is(outcome *string, want string) bool { return outcome != nil && *outcome == want }

// dodged reports whether a dodged event fired in g.
func dodged(g Game) bool {
	return slices.ContainsFunc(g.Events, func(e Event) bool { return e.Dodged })
}

// summarizeGame is game n's entry.
// @spec-link [[rule_playtest_summary_from_saves]]
// @spec-link [[rule_dodged_event_flagged]]
func summarizeGame(set *registry.Set, n int, f GameFiles, cutByLimit bool) (Game, error) {
	s, err := session.Replay(set, f.Save, session.ReplayOptions{Verify: true})
	if err != nil {
		return Game{}, err
	}
	g := Game{N: n, ID: f.ID, Played: f.Save.Tick > 0 || len(f.Log) > 0, Events: []Event{}}
	if r, ok := s.Result(view.Player); ok {
		res := r.Result
		g.Result, g.Outcome, g.Reason = &res, &res.Outcome, &res.Reason
	} else {
		g.CutByLimit = cutByLimit
		g.LeftMidGame = !cutByLimit && g.Played
	}
	state := s.State(view.Player)
	now, err := time.Parse(time.RFC3339, state.Time)
	if err != nil {
		return Game{}, fmt.Errorf("the state's time %q: %w", state.Time, err)
	}
	start := now.Add(-time.Duration(state.Tick) * time.Second)
	for _, ev := range s.Events() {
		if ev.Outcome != sim.EventFiredWithEffect && ev.Outcome != sim.EventFiredWithoutEffect {
			continue
		}
		effect := ev.Outcome == sim.EventFiredWithEffect
		g.Events = append(g.Events, Event{Kind: ev.Kind, ID: ev.ID, Tick: ev.Tick,
			Time:   start.Add(time.Duration(ev.Tick) * time.Second).UTC().Format(time.RFC3339),
			Effect: effect, Dodged: !effect && n > 1})
	}
	if err := realTime(&g, f.Log); err != nil {
		return Game{}, err
	}
	return g, nil
}

// realTime sums the live log's running spans into g's real time and
// speeds: a span runs from a line leaving the game running to the next
// line, a leave, a speed change or the game's end (event end, status
// ended). A span still open at the last line, the server gone without its
// leave, counts nothing.
func realTime(g *Game, log []live.LogLine) error {
	var since time.Time
	target := ""
	for i, l := range log {
		at, err := time.Parse(live.LogTimeLayout, l.RealTime)
		if err != nil {
			return fmt.Errorf("live log line %d: real_time %q: %w", i+1, l.RealTime, err)
		}
		if target != "" {
			d := at.Sub(since).Seconds()
			g.RealTime += d
			*g.Speeds.at(target) += d
		}
		target = ""
		if l.Status == string(live.Running) {
			if g.Speeds.at(l.Target) == nil {
				return fmt.Errorf("live log line %d: target %q is no speed", i+1, l.Target)
			}
			since, target = at, l.Target
		}
	}
	return nil
}

// formatDuration writes d as a scenario writes a duration: its d, h, m and
// s parts, largest first, zero parts left out; 0s for zero.
func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "0s"
	}
	var b strings.Builder
	for _, u := range []struct {
		name string
		size time.Duration
	}{{"d", 24 * time.Hour}, {"h", time.Hour}, {"m", time.Minute}, {"s", time.Second}} {
		if n := d / u.size; n > 0 {
			b.WriteString(strconv.FormatInt(int64(n), 10) + u.name)
			d -= n * u.size
		}
	}
	return b.String()
}

// ReadGames reads the games in a server data directory's games directory:
// every save, <scenario-id>-<n>.save.json, with its live log beside it
// (none when missing), in creation order, which is n's order.
// @spec-link [[specification_server_data_directory]]
func ReadGames(data string) ([]GameFiles, error) {
	names, err := filepath.Glob(filepath.Join(live.GamesDir(data), "*.save.json"))
	if err != nil {
		return nil, err
	}
	type numbered struct {
		id string
		n  int
	}
	var ids []numbered
	for _, name := range names {
		id := strings.TrimSuffix(filepath.Base(name), ".save.json")
		at := strings.LastIndexByte(id, '-')
		n, err := strconv.Atoi(id[at+1:])
		if at < 0 || err != nil || n < 1 {
			return nil, fmt.Errorf("%s: not a game's save", name)
		}
		ids = append(ids, numbered{id, n})
	}
	slices.SortFunc(ids, func(a, b numbered) int { return a.n - b.n })
	games := make([]GameFiles, 0, len(ids))
	for _, x := range ids {
		doc, err := save.ReadFile(live.SavePath(data, x.id))
		if err != nil {
			return nil, err
		}
		log, err := readLiveLog(live.LogPath(data, x.id))
		if err != nil {
			return nil, err
		}
		games = append(games, GameFiles{ID: x.id, Save: doc, Log: log})
	}
	return games, nil
}

// readLiveLog reads a live log, one JSON object a line; a missing file is
// an empty log.
func readLiveLog(path string) ([]live.LogLine, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lines []live.LogLine
	sc := bufio.NewScanner(bytes.NewReader(data))
	for i := 1; sc.Scan(); i++ {
		if len(bytes.TrimSpace(sc.Bytes())) == 0 {
			continue
		}
		var l live.LogLine
		dec := json.NewDecoder(bytes.NewReader(sc.Bytes()))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&l); err != nil {
			return nil, fmt.Errorf("%s: line %d: %w", path, i, err)
		}
		lines = append(lines, l)
	}
	return lines, sc.Err()
}
