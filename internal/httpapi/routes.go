package httpapi

// @spec-link [[api_http_server]]
// @spec-link [[req_http_api]]
// @spec-link [[rule_scenarios_by_id_only]]
// @spec-link [[rule_saves_author_only]]
// @spec-link [[rule_playtest_mode_server]]
// @spec-link [[rule_run_until_bound]]
// @spec-link [[req_blocking_wait]]
// @spec-link [[specification_join_lease]]

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/stream"
	"github.com/kluthen/arch_gm/internal/view"
)

// handler serves one route; an error is the request's refusal.
type handler func(w http.ResponseWriter, r *http.Request) error

// routes is the API's routes.
func (s *Server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	for pattern, h := range map[string]handler{ // registering each: the order is irrelevant
		routeCreate:      s.create,
		routeList:        s.list,
		routeState:       s.state,
		routeDelete:      s.delete,
		routeJoin:        s.join,
		routeLeave:       s.leave,
		routeSpeed:       s.speed,
		routeWait:        s.wait,
		routeActions:     s.actions,
		routeAct:         s.act,
		routeEstimate:    s.estimate,
		routeAlerts:      s.alerts,
		routeAlertSet:    s.alertSet,
		routeAlertDelete: s.alertDelete,
		routeAlertAck:    s.alertAck,
		routeHistory:     s.history,
		routeNotices:     s.notices,
		routeLedger:      s.ledger,
		routeAlertLog:    s.alertLog,
		routeResult:      s.result,
		routeSave:        s.save,
		routeStream:      s.stream,
		routeScenarios:   s.scenarios,
	} {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if err := h(w, r); err != nil {
				writeError(w, s.cfg.Logf, err)
			}
		})
	}
	return mux
}

// game is the game the request's path names: refused no_such_game when
// the server does not hold it, shutting_down once the shutdown has begun.
func (s *Server) game(r *http.Request) (*live.Game, error) {
	if s.shutting.Load() {
		return nil, live.ErrShutdown
	}
	g := s.cfg.Driver.Game(r.PathValue("id"))
	if g == nil {
		return nil, fmt.Errorf("%w: %s", live.ErrNoGame, r.PathValue("id"))
	}
	return g, nil
}

// read runs f on the request's game between two batches.
func (s *Server) read(r *http.Request, f func(ss *session.Session)) error {
	g, err := s.game(r)
	if err != nil {
		return err
	}
	return g.Read(f)
}

// createBody is POST /v1/games's body: a scenario's id or, for an author,
// a scenario document or a save; exactly one of them, or, on a playtest
// server, none.
type createBody struct {
	Scenario         *string         `json:"scenario"`
	ScenarioDocument json.RawMessage `json:"scenario_document"`
	Save             json.RawMessage `json:"save"`
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) error {
	var b createBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	given := 0
	for _, set := range []bool{b.Scenario != nil, b.ScenarioDocument != nil, b.Save != nil} {
		if set {
			given++
		}
	}
	if given == 0 && s.cfg.Playtest != "" {
		b.Scenario = &s.cfg.Playtest
		given = 1
	}
	if given != 1 {
		return refuse(codeInvalidRequest, "", "the body gives exactly one of scenario, scenario_document and save; only a playtest server accepts a body naming no scenario")
	}
	if b.Scenario == nil {
		if err := s.authorOnly("creating a game from a scenario document or a save"); err != nil {
			return err
		}
	}
	if s.shutting.Load() {
		return live.ErrShutdown
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.Playtest != "" {
		if *b.Scenario != s.cfg.Playtest {
			return refuse(codeInvalidParams, "scenario", "this playtest server serves the scenario %s only", s.cfg.Playtest)
		}
		if s.created >= s.cfg.MaxGames {
			return refuse(codePlaytestLimit, "", "this playtest server has created its %d games", s.cfg.MaxGames)
		}
	}
	g, err := s.createGame(b)
	if err != nil {
		return err
	}
	s.created++
	writeJSON(w, http.StatusCreated, GameRef{API: API, ID: g.ID()})
	return nil
}

// createGame creates the game body names. A scenario is named by its id
// only, resolved under the scenarios root: no file a client names is
// opened.
func (s *Server) createGame(b createBody) (*live.Game, error) {
	d := s.cfg.Driver
	switch {
	case b.Scenario != nil:
		g, err := d.Create(*b.Scenario)
		if errors.Is(err, live.ErrNoScenario) {
			return nil, refuse(codeInvalidParams, "scenario", "%q is not the id of a scenario this server holds", *b.Scenario)
		}
		return g, err
	case b.ScenarioDocument != nil:
		if len(b.ScenarioDocument) > scenario.MaxFileSize {
			return nil, refuse(codeTooLarge, "scenario_document", "the scenario is over its %d-byte (1 MiB) limit", scenario.MaxFileSize)
		}
		sc, err := scenario.Load(s.cfg.Set, b.ScenarioDocument, scenario.Input{JSON: true})
		if err != nil {
			return nil, refuse(codeInvalidParams, "scenario_document", "the scenario is invalid: %v", err)
		}
		return d.CreateScenario(sc)
	default:
		doc, err := save.Read(bytes.NewReader(b.Save))
		if errors.Is(err, save.ErrTooLarge) {
			return nil, refuse(codeTooLarge, "save", "%v", err)
		}
		if err != nil {
			return nil, refuse(codeInvalidParams, "save", "%v", err)
		}
		g, err := d.CreateSave(doc)
		if err != nil && !errors.Is(err, live.ErrShutdown) {
			return nil, refuse(codeInvalidParams, "save", "%v", err)
		}
		return g, err
	}
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) error {
	out := Listing{API: API, Games: []GameEntry{}}
	for _, g := range s.cfg.Driver.Games() {
		var e GameEntry
		err := g.Read(func(ss *session.Session) {
			st := ss.State(view.Player)
			e = GameEntry{ID: g.ID(), Scenario: ScenarioRef{ID: st.Scenario.ID, Title: st.Scenario.Title}, Tick: st.Tick, Time: st.Time}
			if res, ended := ss.Result(view.Player); ended {
				e.Outcome, e.Reason = &res.Outcome, &res.Reason
			}
		})
		if errors.Is(err, live.ErrNoGame) {
			continue // deleted since the listing was taken
		}
		if err != nil {
			return err
		}
		in, err := g.Info()
		if errors.Is(err, live.ErrNoGame) {
			continue
		}
		if err != nil {
			return err
		}
		e.Status, e.Leased, e.Created = string(in.Status), in.Leased, in.Created.UTC().Format(CreatedLayout)
		out.Games = append(out.Games, e)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) error {
	v, err := queryView(r)
	if err != nil {
		return err
	}
	g, err := s.game(r)
	if err != nil {
		return err
	}
	d, err := g.State(v)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}

func (s *Server) delete(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.game(r); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := s.cfg.Driver.Delete(id); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, GameRef{API: API, ID: id})
	return nil
}

// status answers join, leave and a speed change: the game as it then
// stands, and the lease a join started.
func (s *Server) status(w http.ResponseWriter, g *live.Game, lease string) error {
	in, err := g.Info()
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, GameStatus{API: API, ID: in.ID, Status: string(in.Status), Tick: in.Tick,
		Time: in.Time.UTC().Format(time.RFC3339), Speed: Speed{Target: in.Target, Achieved: in.Achieved}, Lease: lease})
	return nil
}

// joinBody is POST join's body, which a join may leave out: lease true
// starts a lease.
type joinBody struct {
	Lease json.RawMessage `json:"lease"`
}

func (s *Server) join(w http.ResponseWriter, r *http.Request) error {
	leased := false
	if r.ContentLength != 0 {
		var b joinBody
		if err := decodeBody(r, &b); err != nil {
			return err
		}
		if b.Lease != nil {
			if err := json.Unmarshal(b.Lease, &leased); err != nil || bytes.Equal(b.Lease, []byte("null")) {
				return refuse(codeInvalidParams, "lease", "lease is neither true nor false")
			}
		}
	}
	g, err := s.game(r)
	if err != nil {
		return err
	}
	if !leased {
		if err := g.Join(); err != nil {
			return err
		}
		return s.status(w, g, "")
	}
	lease, err := g.JoinLeased()
	if err != nil {
		return err
	}
	return s.status(w, g, lease)
}

func (s *Server) leave(w http.ResponseWriter, r *http.Request) error {
	g, err := s.game(r)
	if err != nil {
		return err
	}
	if err := g.Leave(); err != nil {
		return err
	}
	return s.status(w, g, "")
}

// speedBody is PUT speed's body: speed a number of the ladder or "max",
// until an instant or "month-end", for max only.
type speedBody struct {
	Speed json.RawMessage `json:"speed"`
	Until *string         `json:"until"`
}

func (s *Server) speed(w http.ResponseWriter, r *http.Request) error {
	var b speedBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	g, err := s.game(r)
	if err != nil {
		return err
	}
	// The ladder's speeds are numbers, max a string: nothing is coerced, and
	// anything else is off the ladder.
	name := ""
	var text string
	if json.Unmarshal(b.Speed, &text) == nil {
		if text == live.Max {
			name = text
		}
	} else if len(b.Speed) > 0 && b.Speed[0] >= '0' && b.Speed[0] <= '9' {
		name = string(b.Speed)
	}
	until := ""
	if b.Until != nil {
		if *b.Until == "" {
			return refuse(codeInvalidParams, "until", "until is empty")
		}
		until = *b.Until
	}
	sp, err := live.ParseSpeed(name, until)
	if err != nil {
		return err
	}
	if err := g.SetSpeed(sp); err != nil {
		return err
	}
	return s.status(w, g, "")
}

func (s *Server) wait(w http.ResponseWriter, r *http.Request) error {
	timeout, err := queryDuration(r, "timeout", time.Second, live.MaxWaitTimeout)
	if err != nil {
		return err
	}
	since, given, err := queryTick(r, "since", 0)
	if err != nil {
		return err
	}
	g, err := s.game(r)
	if err != nil {
		return err
	}
	effective := timeout
	if effective == 0 {
		effective = live.DefaultWaitTimeout
	}
	if err := extendDeadlines(w, time.Now().Add(effective+s.writeTimeout)); err != nil {
		return err
	}
	var at *int64
	if given {
		at = &since
	}
	res, err := g.Wait(r.Context(), timeout, at)
	if err != nil {
		return err
	}
	tl := Timeline{Start: calendar.Instant(res.Time, -res.Tick)}
	d := WaitDocument{API: API, Reason: res.Reason, Since: res.Since, Tick: res.Tick, Time: tl.At(res.Tick),
		Status: string(res.Status), Speed: Speed{Target: res.Target, Achieved: res.Achieved},
		Alerts: res.Alerts, AlertChanges: []AlertEntry{}, Notices: []NoticeEntry{}}
	for i, ch := range res.AlertChanges {
		unit := ch.Unit.String()
		d.AlertChanges = append(d.AlertChanges, AlertEntry{N: res.AlertChangesFirst + i, Tick: ch.Tick, Time: tl.At(ch.Tick), Rule: ch.Rule,
			Condition: ch.Condition, State: stream.AlertState(ch.Change.String()), Unit: unit,
			Value: stream.AlertValue(unit, ch.Value.Data, ch.Value.Int, ch.Value.Float)})
	}
	for i, n := range res.Notices {
		e := NoticeEntry{N: res.NoticesFirst + i, Tick: n.Tick, Time: tl.At(n.Tick), Kind: string(n.Kind), Severity: n.Severity.String(),
			Text: n.Text, Fields: []stream.NoticeField{}}
		for _, f := range n.Fields {
			e.Fields = append(e.Fields, stream.NoticeField{Name: f.Name, Value: f.Value})
		}
		d.Notices = append(d.Notices, e)
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}

func (s *Server) actions(w http.ResponseWriter, r *http.Request) error {
	var d any
	if err := s.read(r, func(ss *session.Session) { d = ss.Actions(view.Player) }); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}

// actBody is POST actions's body.
type actBody struct {
	Kind   string                     `json:"kind"`
	Target string                     `json:"target"`
	Params map[string]json.RawMessage `json:"params"`
}

// accepted answers an accepted submission: the tick it is stamped with.
func accepted(w http.ResponseWriter, tick int64, err error) error {
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, Accepted{API: API, Tick: tick})
	return nil
}

func (s *Server) act(w http.ResponseWriter, r *http.Request) error {
	var b actBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	g, err := s.game(r)
	if err != nil {
		return err
	}
	if b.Params == nil {
		b.Params = map[string]json.RawMessage{}
	}
	tick, err := g.Act(b.Kind, b.Target, b.Params)
	return accepted(w, tick, err)
}

// estimateBody is POST policies/estimate's body.
type estimateBody struct {
	Target string                     `json:"target"`
	Params map[string]json.RawMessage `json:"params"`
}

// estimate answers the estimate of an unsaved policy: read only, no game
// time moves and nothing is saved (MS v0.5 §21.3, D483).
//
// @spec-link [[rule_policy_estimate]]
func (s *Server) estimate(w http.ResponseWriter, r *http.Request) error {
	var b estimateBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	if b.Params == nil {
		b.Params = map[string]json.RawMessage{}
	}
	var e view.Estimate
	var serr error
	if err := s.read(r, func(ss *session.Session) { e, serr = ss.PolicyEstimate(b.Target, b.Params) }); err != nil {
		return err
	}
	if serr != nil {
		return serr
	}
	writeJSON(w, http.StatusOK, e)
	return nil
}

func (s *Server) alerts(w http.ResponseWriter, r *http.Request) error {
	var d AlertsDocument
	if err := s.read(r, func(ss *session.Session) { d = Alerts(ss, view.Player) }); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}

// alertBody is POST alerts's body.
type alertBody struct {
	Rule      string `json:"rule"`
	Condition string `json:"condition"`
}

func (s *Server) alertSet(w http.ResponseWriter, r *http.Request) error {
	var b alertBody
	if err := decodeBody(r, &b); err != nil {
		return err
	}
	g, err := s.game(r)
	if err != nil {
		return err
	}
	tick, err := g.AlertSet(b.Rule, b.Condition)
	return accepted(w, tick, err)
}

func (s *Server) alertDelete(w http.ResponseWriter, r *http.Request) error {
	g, err := s.game(r)
	if err != nil {
		return err
	}
	tick, err := g.AlertDelete(r.PathValue("rule"))
	return accepted(w, tick, err)
}

func (s *Server) alertAck(w http.ResponseWriter, r *http.Request) error {
	g, err := s.game(r)
	if err != nil {
		return err
	}
	tick, err := g.AlertAck(r.PathValue("rule"))
	return accepted(w, tick, err)
}

// history answers the samples whose minute starts in [from, to): by
// default from the game's start to the instant it is at.
func (s *Server) history(w http.ResponseWriter, r *http.Request) error {
	g, err := s.game(r)
	if err != nil {
		return err
	}
	var d History
	var refused error
	err = g.Read(func(ss *session.Session) {
		tl := TimelineOf(ss)
		from, err := queryInstant(r, "from", tl.Start)
		if err != nil {
			refused = err
			return
		}
		to, err := queryInstant(r, "to", calendar.Instant(tl.Start, ss.Tick()))
		if err != nil {
			refused = err
			return
		}
		series, err := ss.History(view.Player, r.PathValue("observable"), from, to)
		if err != nil {
			refused = err
			return
		}
		d = HistoryOf(series)
	})
	if err != nil {
		return err
	}
	if refused != nil {
		return refused
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}

// journal answers a journal from ?since=.
func (s *Server) journal(w http.ResponseWriter, r *http.Request, read func(ss *session.Session, tl Timeline, since int64) any) error {
	since, _, err := queryTick(r, "since", 0)
	if err != nil {
		return err
	}
	var d any
	if err := s.read(r, func(ss *session.Session) { d = read(ss, TimelineOf(ss), since) }); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}

func (s *Server) notices(w http.ResponseWriter, r *http.Request) error {
	return s.journal(w, r, func(ss *session.Session, tl Timeline, since int64) any { return Notices(ss, tl, since) })
}

func (s *Server) ledger(w http.ResponseWriter, r *http.Request) error {
	return s.journal(w, r, func(ss *session.Session, tl Timeline, since int64) any { return Ledger(ss, tl, since) })
}

func (s *Server) alertLog(w http.ResponseWriter, r *http.Request) error {
	return s.journal(w, r, func(ss *session.Session, tl Timeline, since int64) any { return AlertLog(ss, tl, since) })
}

// result answers the end-of-game result in ?view=, null while the game
// runs.
func (s *Server) result(w http.ResponseWriter, r *http.Request) error {
	v, err := queryView(r)
	if err != nil {
		return err
	}
	var d *session.Result
	if err := s.read(r, func(ss *session.Session) {
		if res, ended := ss.Result(v); ended {
			d = &res
		}
	}); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}

func (s *Server) save(w http.ResponseWriter, r *http.Request) error {
	var d *save.Document
	if err := s.read(r, func(ss *session.Session) { d = ss.Save() }); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}
