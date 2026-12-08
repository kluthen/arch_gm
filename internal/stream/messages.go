// Package stream is the state stream (MS §14.7): one sequence of JSON
// messages, rendered through a view, the same over server-sent events and
// in an NDJSON file. One frame cutter builds it from a session fed after
// every tick; the headless stream replays a save through the session's one
// replay into it, and the live stream (live.go) builds on the same cutter.
// It is a presentation package: it never imports sim and reads no clock.
package stream

// @spec-link [[specification_state_stream]]
// @spec-link [[req_state_stream]]
// @spec-link [[rule_frames_carry_span_aggregates]]

import (
	"encoding/json"

	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// API is the version the hello message carries: the engine API's.
const API = session.API

// The message types, as the type field and the server-sent event name.
const (
	TypeHello  = "hello"
	TypeFrame  = "frame"
	TypeNotice = "notice"
	TypeAction = "action"
	TypeAlert  = "alert"
	TypeLedger = "ledger"
	TypeSpeed  = "speed"
	TypeEnd    = "end"
)

// Message is one message of a stream: *Hello, *Frame, *Notice, *Action,
// *Alert, *Ledger, *Speed or *End.
type Message interface {
	header() *Header
}

// Header is what every message carries first: its type, its sequence
// number in its stream, from 1, and the tick it is about.
type Header struct {
	Type string `json:"type"`
	Seq  int64  `json:"seq"`
	Tick int64  `json:"tick"`
}

func (h *Header) header() *Header { return h }

// Head is message m's header.
func Head(m Message) Header { return *m.header() }

// Hello opens a stream.
type Hello struct {
	Header
	API int `json:"api"`
	// Game is the game's id in the server; null for a headless stream.
	Game        *string           `json:"game"`
	Scenario    HelloScenario     `json:"scenario"`
	Start       string            `json:"start"`
	End         string            `json:"end"`
	View        string            `json:"view"`
	Observables []ObservableEntry `json:"observables"`
}

// HelloScenario names the scenario played.
type HelloScenario struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// ObservableEntry is one observable of the stream's view.
type ObservableEntry struct {
	Name string `json:"name"`
	Unit string `json:"unit"`
}

// Frame is one span of game time, the ticks from_tick … to_tick−1 that ran
// in it; its time is to_tick's instant, where the span ends.
type Frame struct {
	Header
	FromTick int64  `json:"from_tick"`
	ToTick   int64  `json:"to_tick"`
	Time     string `json:"time"`
	Status   string `json:"status"`
	// Observables are the boxes' sampled readings (box.observable), each
	// aggregated over the minute samples taken in the span.
	Observables map[string]Aggregate `json:"observables"`
	Customers   int64                `json:"customers"`
	MRR         string               `json:"mrr"`
	Cash        string               `json:"cash"`
	Unbilled    string               `json:"unbilled"`
	// Speed is a live game's, left out of a headless stream.
	Speed *FrameSpeed `json:"speed,omitempty"`
	// Omniscient is what the omniscient view adds.
	Omniscient *FrameOmniscient `json:"omniscient,omitempty"`
}

// Aggregate is one observable over a span: the minimum, maximum and mean
// of the samples with data, the last sample, each null for no data, and
// the samples taken. A span that took no sample repeats the latest one,
// with samples 0.
type Aggregate struct {
	Min     *float64 `json:"min"`
	Max     *float64 `json:"max"`
	Mean    *float64 `json:"mean"`
	Last    *float64 `json:"last"`
	Samples int64    `json:"samples"`
}

// FrameSpeed is a live game's speed over the frame.
type FrameSpeed struct {
	Target   string  `json:"target"`
	Achieved float64 `json:"achieved"`
}

// FrameOmniscient is what an omniscient frame adds: every omniscient-only
// observable (the flow quantities, satisfaction, the accumulators)
// aggregated per tick over the span, samples counting the ticks, and each
// box's whole state at the frame's end.
type FrameOmniscient struct {
	Observables map[string]Aggregate `json:"observables"`
	Boxes       []view.BoxStatus     `json:"boxes"`
}

// Notice is a notice, as the session journals it.
type Notice struct {
	Header
	Kind     string        `json:"kind"`
	Severity string        `json:"severity"`
	Text     string        `json:"text"`
	Fields   []NoticeField `json:"fields"`
}

// NoticeField is a notice's field, its value as text.
type NoticeField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Action is an applied action, alert actions included: the action log's
// entry, its tick the one it applied at.
type Action struct {
	Header
	Kind   string                     `json:"kind"`
	Target string                     `json:"target,omitempty"`
	Params map[string]json.RawMessage `json:"params"`
}

// Alert is a change of an alert: the rule, its new state (firing,
// resolved, acknowledged, or deleted with its rule) and the value of the
// condition's observable then.
type Alert struct {
	Header
	Rule      string `json:"rule"`
	Condition string `json:"condition"`
	State     string `json:"state"`
	Unit      string `json:"unit"`
	// Value is a number in its unit, money as a decimal string, null for
	// no data.
	Value any `json:"value"`
}

// Ledger is a cash entry.
type Ledger struct {
	Header
	Kind         string `json:"kind"`
	Subject      string `json:"subject"`
	Description  string `json:"description"`
	Amount       string `json:"amount"`
	BalanceAfter string `json:"balance_after"`
}

// Speed is a live game's change of status or speed, with its reason.
type Speed struct {
	Header
	Status string `json:"status"`
	Target string `json:"target"`
	Reason string `json:"reason"`
}

// End closes a stream once the game has ended: the result in the stream's
// view.
type End struct {
	Header
	Result session.Result `json:"result"`
}

// typeOf is message m's type.
func typeOf(m Message) string {
	switch m.(type) {
	case *Hello:
		return TypeHello
	case *Frame:
		return TypeFrame
	case *Notice:
		return TypeNotice
	case *Action:
		return TypeAction
	case *Alert:
		return TypeAlert
	case *Ledger:
		return TypeLedger
	case *Speed:
		return TypeSpeed
	case *End:
		return TypeEnd
	}
	panic("stream: a message of no known type")
}
