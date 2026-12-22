package httpapi

// @spec-link [[req_http_api]]
// @spec-link [[api_author_commands]]

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/stream"
	"github.com/kluthen/arch_gm/internal/view"
)

// The documents the routes return that no lower package defines. The
// author commands print the same types with --json (api_author_commands),
// and archgm schema api describes them all. Every document carries "api".

// API is the API's version, the engine API's.
// @spec-link [[api_http_server]]
const API = session.API

// GameRef is a game named in a response: POST /v1/games's and DELETE
// /v1/games/{id}'s document.
type GameRef struct {
	API int    `json:"api"`
	ID  string `json:"id"`
}

// Listing is GET /v1/games: the server's games, in creation order.
type Listing struct {
	API   int         `json:"api"`
	Games []GameEntry `json:"games"`
}

// GameEntry is a game in the listing.
// @spec-link [[rule_games_listing_fields]]
type GameEntry struct {
	ID       string      `json:"id"`
	Scenario ScenarioRef `json:"scenario"`
	Status   string      `json:"status"`
	Tick     int64       `json:"tick"`
	Time     string      `json:"time"`
	Outcome  *string     `json:"outcome"`
	Reason   *string     `json:"reason"`
	Leased   bool        `json:"leased"`
	Created  string      `json:"created"`
}

// CreatedLayout is the games listing's creation time: RFC 3339, UTC, to
// the nanosecond, so the times of games created in one second still order
// them.
// @spec-link [[rule_games_listing_fields]]
const CreatedLayout = "2006-01-02T15:04:05.000000000Z"

// ScenarioRef is a scenario named in the listing.
type ScenarioRef struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// GameStatus is the game as it stands after join, leave or a speed change.
type GameStatus struct {
	API    int    `json:"api"`
	ID     string `json:"id"`
	Status string `json:"status"`
	Tick   int64  `json:"tick"`
	Time   string `json:"time"`
	Speed  Speed  `json:"speed"`
	// Lease is the lease a join with a lease started; absent otherwise.
	Lease string `json:"lease,omitempty"`
}

// Speed is a live game's speed.
type Speed struct {
	Target   string  `json:"target"`
	Achieved float64 `json:"achieved"`
}

// WaitDocument is what a wait returns: why, where the game stands, and
// what happened since its since.
type WaitDocument struct {
	API          int           `json:"api"`
	Reason       string        `json:"reason"`
	Since        int64         `json:"since"`
	Tick         int64         `json:"tick"`
	Time         string        `json:"time"`
	Status       string        `json:"status"`
	Speed        Speed         `json:"speed"`
	Alerts       []view.Alert  `json:"alerts"`
	AlertChanges []AlertEntry  `json:"alert_changes"`
	Notices      []NoticeEntry `json:"notices"`
}

// Accepted is an accepted submission, an action or an alert action: the
// tick it is stamped with.
type Accepted struct {
	API  int   `json:"api"`
	Tick int64 `json:"tick"`
}

// NoticesDocument is the notices journal from a tick: tick is where the
// game stands when read, the next read's since.
type NoticesDocument struct {
	API     int           `json:"api"`
	Tick    int64         `json:"tick"`
	Notices []NoticeEntry `json:"notices"`
}

// LedgerDocument is the ledger journal from a tick.
type LedgerDocument struct {
	API    int           `json:"api"`
	Tick   int64         `json:"tick"`
	Ledger []LedgerEntry `json:"ledger"`
}

// AlertLogDocument is the alert log from a tick.
type AlertLogDocument struct {
	API      int          `json:"api"`
	Tick     int64        `json:"tick"`
	AlertLog []AlertEntry `json:"alert_log"`
}

// AlertsDocument is the alert rules, each with its alert's state, and the
// game's limit on alert rules.
type AlertsDocument struct {
	API    int         `json:"api"`
	Tick   int64       `json:"tick"`
	Alerts []AlertRule `json:"alerts"`
	Limit  int         `json:"limit"`
}

// Rules are the document's rules as the state document gives them.
func (d AlertsDocument) Rules() []view.Alert {
	out := make([]view.Alert, 0, len(d.Alerts))
	for _, a := range d.Alerts {
		out = append(out, a.Alert)
	}
	return out
}

// AlertRule is an alert rule in the alerts listing: the state document's
// rule, rule, condition and state, then its condition's parts, whether
// its alert is acknowledged, the observable's value now and since when
// the alert is in its state.
// @spec-link [[rule_alerts_listing_fields]]
type AlertRule struct {
	view.Alert
	Observable   string `json:"observable"`
	Op           string `json:"op"`
	Value        any    `json:"value"`
	Acknowledged bool   `json:"acknowledged"`
	Observed     any    `json:"observed"`
	Since        string `json:"since"`
}

// NoticeEntry is a notice: the stream's notice message's content with its
// index in the journal, its tick and time.
type NoticeEntry struct {
	N        int                  `json:"n"`
	Tick     int64                `json:"tick"`
	Time     string               `json:"time"`
	Kind     string               `json:"kind"`
	Severity string               `json:"severity"`
	Text     string               `json:"text"`
	Fields   []stream.NoticeField `json:"fields"`
}

// LedgerEntry is a cash entry: the stream's ledger message's content with
// its index in the journal, its tick and time.
type LedgerEntry struct {
	N            int    `json:"n"`
	Tick         int64  `json:"tick"`
	Time         string `json:"time"`
	Kind         string `json:"kind"`
	Subject      string `json:"subject"`
	Description  string `json:"description"`
	Amount       string `json:"amount"`
	BalanceAfter string `json:"balance_after"`
}

// AlertEntry is an alert change: the stream's alert message's content with
// its index in the alert log, its tick and time.
type AlertEntry struct {
	N         int    `json:"n"`
	Tick      int64  `json:"tick"`
	Time      string `json:"time"`
	Rule      string `json:"rule"`
	Condition string `json:"condition"`
	State     string `json:"state"`
	Unit      string `json:"unit"`
	Value     any    `json:"value"`
}

// History is an observable's minute samples.
type History struct {
	API        int      `json:"api"`
	Observable string   `json:"observable"`
	Unit       string   `json:"unit"`
	Samples    []Sample `json:"samples"`
}

// Sample is a minute sample: dated at its minute's start, its value at the
// minute's end in the observable's unit (money as an amount's text), null
// for no data.
type Sample struct {
	Time  string `json:"time"`
	Value any    `json:"value"`
}

// Timeline gives a game's ticks their instants: tick 0 at Start.
type Timeline struct {
	Start time.Time
}

// TimelineOf is session s's timeline.
func TimelineOf(s *session.Session) Timeline {
	now, err := time.Parse(time.RFC3339, s.State(view.Player).Time)
	if err != nil {
		panic(fmt.Sprintf("httpapi: the state document's time: %v", err))
	}
	return Timeline{Start: calendar.Instant(now, -s.Tick())}
}

// At is tick's instant, as a document gives it.
func (tl Timeline) At(tick int64) string {
	return registry.InstantText(calendar.Instant(tl.Start, tick))
}

// NoticeEntries are the notices emitted at or after tick since.
// @spec-link [[rule_journals_resume_exactly]]
func NoticeEntries(s *session.Session, tl Timeline, since int64) []NoticeEntry {
	out := []NoticeEntry{}
	first := s.NoticesFirst(since)
	for i, m := range stream.NoticeMessages(s, since) {
		out = append(out, NoticeEntry{N: first + i, Tick: m.Tick, Time: tl.At(m.Tick), Kind: m.Kind, Severity: m.Severity,
			Text: m.Text, Fields: m.Fields})
	}
	return out
}

// Notices is the notices journal from tick since.
func Notices(s *session.Session, tl Timeline, since int64) NoticesDocument {
	return NoticesDocument{API: API, Tick: s.Tick(), Notices: NoticeEntries(s, tl, since)}
}

// Ledger is the ledger journal from tick since.
// @spec-link [[rule_journals_resume_exactly]]
func Ledger(s *session.Session, tl Timeline, since int64) LedgerDocument {
	out := []LedgerEntry{}
	first := s.LedgerFirst(since)
	for i, m := range stream.LedgerMessages(s, since) {
		out = append(out, LedgerEntry{N: first + i, Tick: m.Tick, Time: tl.At(m.Tick), Kind: m.Kind, Subject: m.Subject,
			Description: m.Description, Amount: m.Amount, BalanceAfter: m.BalanceAfter})
	}
	return LedgerDocument{API: API, Tick: s.Tick(), Ledger: out}
}

// AlertLog is the alert log from tick since.
// @spec-link [[rule_journals_resume_exactly]]
func AlertLog(s *session.Session, tl Timeline, since int64) AlertLogDocument {
	out := []AlertEntry{}
	first := s.AlertLogFirst(since)
	for i, m := range stream.AlertMessages(s, since) {
		out = append(out, AlertEntry{N: first + i, Tick: m.Tick, Time: tl.At(m.Tick), Rule: m.Rule, Condition: m.Condition,
			State: m.State, Unit: m.Unit, Value: m.Value})
	}
	return AlertLogDocument{API: API, Tick: s.Tick(), AlertLog: out}
}

// AlertLimit is the alert rules a game holds at most
// (rule_alerts_listing_fields).
// @spec-link [[rule_alerts_listing_fields]]
const AlertLimit = 32

// Alerts is the alert rules in view v, each read from the session: its
// alert's state (Alerts), its condition's parts as CheckCondition parses
// them, the observable's value now (Read, in view v: no value when the
// name is not in v), and since when the alert is in
// its state: the tick of the rule's last change in the alert log, or of
// its setting when its alert has not changed since.
// @spec-link [[rule_alerts_listing_fields]]
func Alerts(s *session.Session, v view.View) AlertsDocument {
	tl := TimelineOf(s)
	since := map[string]int64{}
	for _, a := range s.ActionLog(0) {
		if a.Kind != "alert_set" {
			continue
		}
		var rule string
		if err := json.Unmarshal(a.Params["rule"], &rule); err != nil {
			panic(fmt.Sprintf("httpapi: an alert_set action's rule %s: %v", a.Params["rule"], err))
		}
		since[rule] = a.Tick
	}
	for _, ch := range s.AlertLog(0) {
		since[ch.Rule] = max(since[ch.Rule], ch.Tick)
	}
	observables := map[string]session.Observable{}
	for _, o := range s.Observables(v) {
		observables[o.Name] = o
	}
	d := AlertsDocument{API: API, Tick: s.Tick(), Alerts: []AlertRule{}, Limit: AlertLimit}
	for _, a := range s.Alerts(v) {
		// The rule's condition was checked when it was set: it parses.
		c, err := s.CheckCondition(view.Omniscient, a.Condition)
		if err != nil {
			panic(fmt.Sprintf("httpapi: rule %s's condition: %v", a.Rule, err))
		}
		r := AlertRule{Alert: a, Observable: c.Name, Op: c.Op.String(), Acknowledged: a.State == stateAcknowledged,
			Since: tl.At(since[a.Rule])}
		if c.Limit != "" {
			r.Value = c.Limit
		}
		if o, held := observables[c.Name]; held {
			if f, data := s.Read(o); data {
				r.Observed = stream.AlertValue(o.Unit, true, int64(f), f)
			}
		}
		d.Alerts = append(d.Alerts, r)
	}
	return d
}

// stateAcknowledged is the state of a firing alert the player has
// acknowledged.
const stateAcknowledged = "acknowledged"

// HistoryOf is a series as the history route gives it.
func HistoryOf(series session.Series) History {
	unit := series.Unit.String()
	h := History{API: API, Observable: series.Observable, Unit: unit, Samples: []Sample{}}
	for _, smp := range series.Samples {
		v := smp.Value
		h.Samples = append(h.Samples, Sample{Time: smp.Time.UTC().Format(time.RFC3339),
			Value: stream.AlertValue(unit, v.Data, v.Int, v.Float)})
	}
	return h
}
