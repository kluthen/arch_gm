package session

// @spec-link [[req_save_and_replay]]
// @spec-link [[specification_state_optional_sections]]

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/version"
)

// sessionMagic opens the payload's session part.
const sessionMagic = "archgm-session"

// sessionVersion is the session part's version.
const sessionVersion = 1

// Snapshot captures the session at its last checkpoint, which must be the
// tick the game is at: the running engine's version, the save's scenario
// hash, that tick, the number and ActionsHash of the actions stamped
// before it, and the payload: the simulation state (sim.Game.Encode, its
// optional sections included), whose hash is the checkpoint, the outputs the encoding leaves out
// (sim.Game.EncodeOutputs) and the session's own part (the notices
// journal, the alert log and the minute histories), each an int64 byte
// length then its bytes. Writing it beside the save is the caller's.
// @spec-link [[specification_snapshot_validity]]
func (s *Session) Snapshot() (*save.Snapshot, error) {
	t := s.g.Tick()
	if len(s.checkpoints) == 0 || s.checkpoints[len(s.checkpoints)-1].Tick != t {
		return nil, fmt.Errorf("session: a snapshot is taken at a daily checkpoint; tick %d is not the last one", t)
	}
	before := s.actionsBefore(t)
	var p pbuf
	p.bytes(s.g.Encode())
	p.bytes(s.g.EncodeOutputs())
	p.bytes(s.encodeOwn())
	return &save.Snapshot{
		Engine: version.EngineVersion, Scenario: s.embed.SHA256, Tick: t,
		Actions: int64(len(before)), ActionsHash: save.ActionsHash(before), Payload: p.buf,
	}, nil
}

// FromSnapshot reports whether Load restored the session from its
// snapshot rather than replaying the save in full.
func (s *Session) FromSnapshot() bool { return s.fromSnapshot }

// actionsBefore are the logged actions stamped before tick t.
func (s *Session) actionsBefore(t int64) []save.Action {
	return stampedBefore(s.actions, t)
}

// stampedBefore are the actions, in tick order, stamped before tick t.
func stampedBefore(actions []save.Action, t int64) []save.Action {
	n := 0
	for n < len(actions) && actions[n].Tick < t {
		n++
	}
	return actions[:n]
}

// fromSnapshot is the session snap restores for doc, before the rest of
// doc is replayed; nil when snap is not valid for doc and this engine
// (specification_snapshot_validity): then it is ignored, never an error.
// @spec-link [[specification_snapshot_validity]]
// @spec-link [[rule_snapshot_is_a_load_cache]]
func fromSnapshot(set *registry.Set, doc *save.Document, snap *save.Snapshot) *Session {
	if snap.Engine != version.EngineVersion || doc.Engine != version.EngineVersion ||
		snap.Scenario != doc.Scenario.SHA256 || doc.Check() != nil {
		return nil
	}
	upTo := -1
	for i, c := range doc.Checkpoints {
		if c.Tick == snap.Tick {
			upTo = i
		}
	}
	if upTo < 0 {
		return nil
	}
	before := stampedBefore(doc.Actions, snap.Tick)
	if int64(len(before)) != snap.Actions || save.ActionsHash(before) != snap.ActionsHash {
		return nil
	}
	sections, ok := splitPayload(snap.Payload)
	if !ok {
		return nil
	}
	sc, err := scenario.Load(set, doc.Scenario.Document, scenario.Input{JSON: true})
	if err != nil {
		return nil
	}
	if hash, err := scenario.Hash(set, sc); err != nil || hash != doc.Scenario.SHA256 {
		return nil
	}
	// The same decoder as any restore: the optional sections read are those
	// the save's scenario has.
	g, err := sim.Restore(sc, set, sections[0], sections[1])
	if err != nil || g.Tick() != snap.Tick || g.Hash() != doc.Checkpoints[upTo].State {
		return nil
	}
	embed := doc.Scenario
	embed.Document = append(json.RawMessage(nil), doc.Scenario.Document...)
	s := &Session{
		set: set, sc: sc, g: g, embed: embed,
		actions: make([]save.Action, 0, len(before)), checkpoints: append([]save.Checkpoint{}, doc.Checkpoints[:upTo+1]...),
		hist: newHistories(g, sc.Start), fromSnapshot: true,
	}
	for _, a := range before {
		s.actions = append(s.actions, cloneAction(a))
	}
	if s.decodeOwn(sections[2]) != nil {
		return nil
	}
	s.pending.reset()
	return s
}

// splitPayload is the payload's three sections; false unless it holds
// exactly three.
func splitPayload(p []byte) ([3][]byte, bool) {
	var out [3][]byte
	for i := range out {
		if len(p) < 8 {
			return out, false
		}
		n := binary.LittleEndian.Uint64(p)
		p = p[8:]
		if n > uint64(len(p)) {
			return out, false
		}
		out[i], p = p[:n:n], p[n:]
	}
	return out, len(p) == 0
}

// pbuf writes the payload's session part: integers, lengths and counts as
// int64, floats as their IEEE 754 bits, booleans and enumerations as one
// byte, strings as their length then their bytes, all little-endian.
type pbuf struct{ buf []byte }

func (p *pbuf) int(v int64)  { p.buf = binary.LittleEndian.AppendUint64(p.buf, uint64(v)) }
func (p *pbuf) byte(v uint8) { p.buf = append(p.buf, v) }
func (p *pbuf) string(s string) {
	p.int(int64(len(s)))
	p.buf = append(p.buf, s...)
}
func (p *pbuf) bytes(b []byte) {
	p.int(int64(len(b)))
	p.buf = append(p.buf, b...)
}

func (p *pbuf) value(v sim.Value) {
	if v.Data {
		p.byte(1)
	} else {
		p.byte(0)
	}
	p.int(v.Int)
	p.int(int64(math.Float64bits(v.Float)))
}

// encodeOwn is the session's part of the payload: the header and version;
// the notices journal; the alert log; the histories, as their observables'
// names, the tick of the last sample, then each sample, oldest first, as
// its minute's first tick and each observable's value.
func (s *Session) encodeOwn() []byte {
	var p pbuf
	p.buf = append(p.buf, sessionMagic...)
	p.int(sessionVersion)
	p.int(int64(len(s.notices)))
	for _, n := range s.notices {
		p.int(n.Tick)
		p.string(string(n.Kind))
		p.int(int64(n.Severity))
		p.string(n.Text)
		p.int(int64(len(n.Fields)))
		for _, f := range n.Fields {
			p.string(f.Name)
			p.string(f.Value)
		}
	}
	p.int(int64(len(s.alertLog)))
	for _, c := range s.alertLog {
		p.int(c.Tick)
		p.string(c.Rule)
		p.string(c.Condition)
		p.byte(uint8(c.Change))
		p.byte(uint8(c.Unit))
		p.value(c.Value)
	}
	h := s.hist
	p.int(int64(len(h.obs)))
	for _, o := range h.obs {
		p.string(o.Name)
	}
	p.int(h.last)
	p.int(int64(h.n))
	for j := range h.n {
		at := (h.head + j) % len(h.ticks)
		p.int(h.ticks[at])
		for k := range h.obs {
			p.value(h.values[k][at])
		}
	}
	return p.buf
}

// preader reads what pbuf writes; its first failure sticks.
type preader struct {
	buf []byte
	err error
}

var errPayload = errors.New("session: the snapshot's payload does not decode")

func (r *preader) take(n int64) []byte {
	if r.err != nil || n < 0 || n > int64(len(r.buf)) {
		r.err = errPayload
		return nil
	}
	b := r.buf[:n]
	r.buf = r.buf[n:]
	return b
}

func (r *preader) int() int64 {
	if b := r.take(8); b != nil {
		return int64(binary.LittleEndian.Uint64(b))
	}
	return 0
}

func (r *preader) byte() uint8 {
	if b := r.take(1); b != nil {
		return b[0]
	}
	return 0
}

func (r *preader) string() string { return string(r.take(r.int())) }

// count reads a list's length, each item taking at least least bytes.
func (r *preader) count(least int64) int {
	n := r.int()
	if r.err == nil && (n < 0 || n > int64(len(r.buf))/least) {
		r.err = errPayload
	}
	if r.err != nil {
		return 0
	}
	return int(n)
}

func (r *preader) value() sim.Value {
	data := r.byte()
	if data > 1 {
		r.err = errPayload
	}
	return sim.Value{Data: data == 1, Int: r.int(), Float: math.Float64frombits(uint64(r.int()))}
}

// decodeOwn sets the session's journals and histories from its part of
// the payload; the histories' observables must be the session's own.
func (s *Session) decodeOwn(b []byte) error {
	r := &preader{buf: b}
	if string(r.take(int64(len(sessionMagic)))) != sessionMagic || r.int() != sessionVersion {
		return errPayload
	}
	s.notices = make([]sim.Notice, r.count(40))
	for i := range s.notices {
		n := sim.Notice{Tick: r.int(), Kind: sim.NoticeKind(r.string()), Severity: sim.Severity(r.int()), Text: r.string()}
		if k := r.count(16); k > 0 {
			n.Fields = make([]sim.Field, k)
			for j := range n.Fields {
				n.Fields[j] = sim.Field{Name: r.string(), Value: r.string()}
			}
		}
		s.notices[i] = n
	}
	s.alertLog = make([]sim.AlertChange, r.count(43))
	for i := range s.alertLog {
		s.alertLog[i] = sim.AlertChange{Tick: r.int(), Rule: r.string(), Condition: r.string(),
			Change: sim.ChangeKind(r.byte()), Unit: sim.Unit(r.byte()), Value: r.value()}
	}
	h := s.hist
	if r.count(8) != len(h.obs) {
		return errPayload
	}
	for _, o := range h.obs {
		if r.string() != o.Name {
			return errPayload
		}
	}
	h.last = r.int()
	n := r.count(8 + 17*int64(len(h.obs)))
	if n > h.size {
		return errPayload
	}
	h.ticks = make([]int64, n, max(n, 64))
	for k := range h.values {
		h.values[k] = make([]sim.Value, n, max(n, 64))
	}
	for j := range n {
		h.ticks[j] = r.int()
		for k := range h.values {
			h.values[k][j] = r.value()
		}
	}
	h.n, h.head = n, 0
	if r.err == nil && len(r.buf) != 0 {
		return errPayload
	}
	return r.err
}
