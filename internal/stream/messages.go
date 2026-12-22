// Package stream is the state stream (MS §14.7): one sequence of JSON
// messages, rendered through a view, the same over server-sent events and
// in an NDJSON file. One frame cutter builds it from a session fed after
// every tick; the headless stream replays a save through the session's one
// replay into it, and the live stream (live.go) builds on the same cutter.
// It is a presentation package: it never imports sim and reads no clock.
package stream

// @spec-link [[req_state_stream]]
// @spec-link [[rule_hardware_rev_moves_on_known_change]]

import (
	"bytes"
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
// @spec-link [[specification_state_stream]]
type Message interface {
	header() *Header
}

// Header is what every message carries first: its type, its sequence
// number in its stream, from 1, and the tick it is about.
// @spec-link [[specification_state_stream]]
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
// @spec-link [[specification_v04_view_documents]]
type Frame struct {
	Header
	FromTick int64  `json:"from_tick"`
	ToTick   int64  `json:"to_tick"`
	Time     string `json:"time"`
	Status   string `json:"status"`
	// Observables are the boxes' sampled readings (box.observable), each
	// aggregated over the minute samples taken in the span.
	Observables map[string]Reading `json:"observables"`
	Customers   int64              `json:"customers"`
	MRR         string             `json:"mrr"`
	Cash        string             `json:"cash"`
	Unbilled    string             `json:"unbilled"`
	// Segments are the customers per segment at the span's end, by the
	// segment's id.
	Segments map[string]int64 `json:"segments"`
	// Objectives are each objective's status at the span's end, in file
	// order.
	Objectives []ObjectiveStatus `json:"objectives"`
	// HardwareRev is a game with a hardware block's counter of the
	// hardware changes the player can know, at the span's end, the same in
	// both views; a client reads the state again when it moves. Left out
	// without a hardware block.
	HardwareRev *int64 `json:"hardware_rev,omitempty"`
	// Speed is a live game's, left out of a headless stream.
	Speed *FrameSpeed `json:"speed,omitempty"`
	// Omniscient is what the omniscient view adds.
	Omniscient *FrameOmniscient `json:"omniscient,omitempty"`
	// Durability is a game with the durability section's backups in
	// progress at the span's end, the same in both views: the runs'
	// progress, the restores' phases and the continuous policies' windows.
	// Left out without the section.
	Durability *FrameDurability `json:"durability,omitempty"`
	// Business are v0.3's business observables (each segment's MRR and
	// tickets, the social mentions) at the span's end, carried as mrr is,
	// each under its name after the frame's other members (MS v0.3 §11.1
	// item 2); a segment's not yet active are left out.
	Business []Figure `json:"-"`
}

// Figure is a business observable's value at a frame's end: money as a
// decimal string, a count as an integer.
// @spec-link [[specification_v03_stream_additions]]
type Figure struct {
	Name  string
	Value any
}

// MarshalJSON writes the frame's members in order, then each business
// figure under its name.
// @spec-link [[specification_v03_stream_additions]]
func (f Frame) MarshalJSON() ([]byte, error) {
	type plain Frame // the frame's members, without this method
	b, err := encode(plain(f))
	if err != nil || len(f.Business) == 0 {
		return b, err
	}
	out := bytes.NewBuffer(bytes.TrimSuffix(b, []byte("}")))
	for _, fig := range f.Business {
		name, err := encode(fig.Name)
		if err != nil {
			return nil, err
		}
		value, err := encode(fig.Value)
		if err != nil {
			return nil, err
		}
		out.WriteByte(',')
		out.Write(name)
		out.WriteByte(':')
		out.Write(value)
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

// encode is v's JSON, HTML escaping off, no final newline.
func encode(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

// Aggregate is one observable over a span: the minimum, maximum and mean
// of the samples with data, the last sample, each null for no data, and
// the samples taken. A span that took no sample repeats the latest one,
// with samples 0.
// @spec-link [[rule_frames_carry_span_aggregates]]
type Aggregate struct {
	Min     *float64 `json:"min"`
	Max     *float64 `json:"max"`
	Mean    *float64 `json:"mean"`
	Last    *float64 `json:"last"`
	Samples int64    `json:"samples"`
}

// Reading is a box's reading over a span: its aggregate, and the minutes
// of the span whose sample was no data, so a short gap inside a valued
// span shows at any cadence. A span that took no sample has 0.
// @spec-link [[rule_frames_carry_span_aggregates]]
type Reading struct {
	Aggregate
	NodataMinutes int64 `json:"nodata_minutes"`
}

// ObjectiveStatus is an objective's status at a frame's end.
type ObjectiveStatus struct {
	Index  int    `json:"index"`
	Status string `json:"status"`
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
//
// A scenario with more boxes adds the lanes block (MS v0.5 §21.5): one
// entry per call, its calls offered and admitted per second as the last
// minute's means, a display feed and not an observable.
type FrameOmniscient struct {
	Observables map[string]Aggregate `json:"observables"`
	Boxes       []view.BoxStatus     `json:"boxes"`
	Lanes       []view.LaneCall      `json:"lanes,omitempty"`
	// Durability is the backups' hidden state at the span's end, with the
	// durability section only (MS v0.5 §21.5).
	Durability *view.OmniscientDurability `json:"durability,omitempty"`
}

// FrameDurability is what a frame carries of the backups the player may
// know (MS v0.5 §21.1): each run in progress's share, each restore's phase
// and progress, each continuous policy's restorable window.
type FrameDurability struct {
	Runs     []FrameRun     `json:"runs"`
	Restores []FrameRestore `json:"restores"`
	Windows  []FrameWindow  `json:"windows"`
}

// FrameRun is a run in progress: its policy, the target it writes and the
// share of its expected size moved.
type FrameRun struct {
	Policy   string  `json:"policy"`
	Target   string  `json:"target"`
	Progress float64 `json:"progress"`
}

// FrameRestore is a restore or a test in progress: its box, what it
// restores, its phase, whether a test, its progress share, whether it is
// paused and its expected end, an instant.
type FrameRestore struct {
	Box         string  `json:"box"`
	What        string  `json:"what"`
	Phase       string  `json:"phase"`
	Test        bool    `json:"test"`
	Progress    float64 `json:"progress"`
	Paused      bool    `json:"paused"`
	ExpectedEnd string  `json:"expected_end,omitempty"`
}

// FrameWindow is a continuous policy's restorable window.
type FrameWindow struct {
	Policy string `json:"policy"`
	From   string `json:"from"`
	To     string `json:"to"`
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
// entry, its tick the one it applied at. A box action that put the box in
// the player's own action in progress carries it as the state document
// has it (view.BoxAction): the new size for a resize, the instant the box
// is due up, the ticks it started and completes at; a rebuild_array, the
// rebuild or the reinstall it started.
// @spec-link [[specification_v04_view_documents]]
type Action struct {
	Header
	Kind        string                     `json:"kind"`
	Target      string                     `json:"target,omitempty"`
	Params      map[string]json.RawMessage `json:"params"`
	Size        *view.Size                 `json:"size,omitempty"`
	UpAt        string                     `json:"up_at,omitempty"`
	StartedTick *int64                     `json:"started_tick,omitempty"`
	DoneTick    *int64                     `json:"done_tick,omitempty"`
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

// Speed is a live game's change of status or speed, or the release of its
// speed's hold: the status, the target speed, the run-until bound in
// force and the rules holding the speed, as the state document has them,
// and the reason.
type Speed struct {
	Header
	Status string   `json:"status"`
	Target string   `json:"target"`
	Until  *string  `json:"until"`
	HeldBy []string `json:"held_by"`
	Reason string   `json:"reason"`
}

// End closes a stream once the game has ended: the result in the stream's
// view.
type End struct {
	Header
	Result session.Result `json:"result"`
}

// typeOf is message m's type.
// @spec-link [[specification_state_stream]]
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
