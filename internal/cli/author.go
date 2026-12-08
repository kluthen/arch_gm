package cli

// @spec-link [[api_author_commands]]
// @spec-link [[req_author_path]]
// @spec-link [[specification_snapshot_validity]]
// @spec-link [[rule_step_is_the_only_way_time_moves]]

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

// The author commands share what is in this file: reading a save and its
// snapshot, stepping it at full speed while capturing the snapshot of the
// last daily checkpoint passed, and writing both back. Each command is a
// file of its own (author_*.go).

// authorGame is the save an author command works on.
type authorGame struct {
	path  string
	s     *session.Session
	start int64 // tick 0's instant, in Unix seconds
	// snap is the snapshot of the last daily checkpoint the command
	// passed, captured while the session was at it; nil when it passed
	// none, and the snapshot beside the save is then left as it is.
	snap *save.Snapshot
	// times prints a time in UTC and in the segments' local times.
	times localTimes
}

// localTimes are the distinct UTC offsets among the segments, in segment
// order: a time printed as text shows in UTC, then in each of them (MS
// §14.5). A JSON document's times are UTC instants only.
type localTimes []*time.Location

// zonesOf is the distinct offsets of the state document's segments.
func zonesOf(segments []view.Segment) localTimes {
	var out localTimes
	seen := map[string]bool{}
	for _, s := range segments {
		if seen[s.UTCOffset] {
			continue
		}
		seen[s.UTCOffset] = true
		minutes, err := registry.ParseUTCOffset(s.UTCOffset)
		if err != nil {
			panic(fmt.Sprintf("cli: segment %s's utc_offset: %v", s.ID, err))
		}
		out = append(out, time.FixedZone(s.UTCOffset, minutes*60))
	}
	return out
}

// localLayout is how a local time prints: the date, the time and its
// offset.
const localLayout = "2006-01-02 15:04:05 -07:00"

// at is an RFC 3339 instant as text prints it: the instant, then its
// local time in each offset, "2027-01-04T10:00:00Z (2027-01-04 11:00:00
// +01:00)". Anything else prints as it is.
func (z localTimes) at(instant string) string {
	t, err := time.Parse(time.RFC3339, instant)
	if err != nil || len(z) == 0 {
		return instant
	}
	out := instant + " ("
	for i, loc := range z {
		if i > 0 {
			out += ", "
		}
		out += t.In(loc).Format(localLayout)
	}
	return out + ")"
}

// authorArgs parses args with fs, flags and arguments in any order, and
// checks that there are from least to most arguments. ok false means the
// command is over with status.
func authorArgs(fs *flag.FlagSet, args []string, least, most int) (pos []string, status int, ok bool) {
	pos, err := parseBenchArgs(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil, exitOK, false
		}
		return nil, exitUsage, false
	}
	if len(pos) < least || len(pos) > most {
		fs.Usage()
		return nil, exitUsage, false
	}
	return pos, exitOK, true
}

// withSave loads the save at path (from the snapshot beside it when that
// is valid; a snapshot that cannot be read is no snapshot), runs do on it
// and, when do succeeded, writes the save back atomically, with the
// snapshot of the last checkpoint passed beside it. A refused command
// writes nothing: the save is left as it was.
func withSave(c command, path string, e *env, do func(a *authorGame) int) int {
	doc, err := save.ReadFile(path)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: %v\n", c.fullName(), err)
		if errors.Is(err, save.ErrInvalid) || errors.Is(err, save.ErrTooLarge) {
			return exitRejected
		}
		return exitUsage
	}
	snap, err := save.ReadSnapshot(save.SnapshotPath(path))
	if err != nil {
		snap = nil
	}
	s, err := session.Load(registries(), doc, session.LoadOptions{Snapshot: snap})
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: %s: %v\n", c.fullName(), path, err)
		return exitRejected
	}
	st := s.State(view.Player)
	a := &authorGame{path: path, s: s, times: zonesOf(st.Segments)}
	if now, err := time.Parse(time.RFC3339, st.Time); err == nil {
		a.start = now.Unix() - s.Tick()
	} else {
		panic(fmt.Sprintf("cli: the state document's time: %v", err))
	}
	if status := do(a); status != exitOK {
		return status
	}
	if err := a.write(); err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: %v\n", c.fullName(), err)
		return exitUsage
	}
	return exitOK
}

// write writes the save back, then the snapshot captured, if any.
func (a *authorGame) write() error {
	if err := save.WriteFile(a.path, a.s.Save()); err != nil {
		return err
	}
	if a.snap != nil {
		return save.WriteSnapshot(save.SnapshotPath(a.path), a.snap)
	}
	return nil
}

// instant is tick t's instant.
func (a *authorGame) instant(t int64) time.Time { return time.Unix(a.start+t, 0).UTC() }

// tickOf is the tick whose start is at.
func (a *authorGame) tickOf(at time.Time) int64 { return at.Unix() - a.start }

// nextMidnight is the first tick after the one the game is at that starts
// at 00:00 UTC: the next daily checkpoint's.
func (a *authorGame) nextMidnight() int64 {
	t := a.s.Tick()
	return t + ticksPerDay - (a.start+t)%ticksPerDay
}

// step runs up to n ticks at full speed, as Session.Step does, in strides
// that end at every daily checkpoint, so the snapshot of the last one
// passed is captured while the session is at it. n below 1 is refused by
// the session.
func (a *authorGame) step(n int64, stopOnAlert bool) (sim.Stop, error) {
	if n < 1 {
		return a.s.Step(n, stopOnAlert)
	}
	var run int64
	for run < n {
		stop, err := a.s.Step(min(n-run, a.nextMidnight()-a.s.Tick()), stopOnAlert)
		run += stop.Ticks
		a.capture()
		if err != nil || stop.Reason != sim.StopDone {
			return sim.Stop{Reason: stop.Reason, Ticks: run}, err
		}
	}
	return sim.Stop{Reason: sim.StopDone, Ticks: run}, nil
}

// capture takes the snapshot when the game is at its last checkpoint.
func (a *authorGame) capture() {
	if snap, err := a.s.Snapshot(); err == nil {
		a.snap = snap
	}
}

// refusal reports a refused operation: the error on stderr and, with
// asJSON, its document on stdout; a game_ended refusal also prints the
// result it carries, the player view's. Its status is 1 for a session
// error, 2 otherwise.
func (a *authorGame) refusal(c command, e *env, asJSON bool, err error) int {
	var se *session.Error
	if !errors.As(err, &se) {
		fmt.Fprintf(e.stderr, "archgm %s: %v\n", c.fullName(), err)
		return exitUsage
	}
	fmt.Fprintf(e.stderr, "archgm %s: %v\n", c.fullName(), se)
	if asJSON {
		if status := printJSON(c, e, se); status != exitOK {
			return status
		}
	} else if se.Result != nil {
		a.writeResult(e.stdout, *se.Result)
	}
	return exitRejected
}

// writeResult prints a result in short text, its end in local times too.
func (a *authorGame) writeResult(w io.Writer, r session.Result) {
	r.End = a.times.at(r.End)
	writeResult(w, r)
}

// printJSON prints document d as archgm prints documents.
func printJSON(c command, e *env, d any) int {
	data, err := encodeDocument(d)
	if err == nil {
		_, err = e.stdout.Write(data)
	}
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: %v\n", c.fullName(), err)
		return exitUsage
	}
	return exitOK
}

// stepReport is what advance and run print: why the game stopped, where
// it stands, and the notices emitted while it ran.
type stepReport struct {
	API int `json:"api"`
	// Reason is why it stopped: done (advance ran its duration), ended
	// (the game ended), or the stop condition that held, as written.
	Reason  string         `json:"reason"`
	Ticks   int64          `json:"ticks"`
	Tick    int64          `json:"tick"`
	Time    string         `json:"time"`
	Status  string         `json:"status"`
	Notices []noticeReport `json:"notices"`
}

// noticeReport is a notice as the author commands print it.
type noticeReport struct {
	Tick     int64         `json:"tick"`
	Time     string        `json:"time"`
	Kind     string        `json:"kind"`
	Severity string        `json:"severity"`
	Text     string        `json:"text"`
	Fields   []fieldReport `json:"fields"`
}

type fieldReport struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (a *authorGame) notices(ns []sim.Notice) []noticeReport {
	out := []noticeReport{}
	for _, n := range ns {
		r := noticeReport{Tick: n.Tick, Time: a.instant(n.Tick).Format(time.RFC3339), Kind: n.Kind,
			Severity: n.Severity.String(), Text: n.Text, Fields: []fieldReport{}}
		for _, f := range n.Fields {
			r.Fields = append(r.Fields, fieldReport(f))
		}
		out = append(out, r)
	}
	return out
}

func (a *authorGame) report(reason string, ticks int64, ns []sim.Notice) stepReport {
	st := a.s.State(view.Player)
	return stepReport{API: session.API, Reason: reason, Ticks: ticks, Tick: st.Tick, Time: st.Time,
		Status: st.Status, Notices: a.notices(ns)}
}

func (a *authorGame) writeNotices(w io.Writer, ns []noticeReport) {
	for _, n := range ns {
		fmt.Fprintf(w, "notice at tick %d, %s: %s %s: %s\n", n.Tick, a.times.at(n.Time), n.Severity, n.Kind, n.Text)
	}
}

// writeReport prints a step's report: an advance that ran its duration
// says so, any other stop says why.
func (a *authorGame) writeReport(w io.Writer, r stepReport) {
	if r.Reason == sim.StopDone.String() {
		fmt.Fprintf(w, "advanced %d ticks to tick %d, %s: %s\n", r.Ticks, r.Tick, a.times.at(r.Time), r.Status)
	} else {
		fmt.Fprintf(w, "stopped (%s) after %d ticks at tick %d, %s: %s\n", r.Reason, r.Ticks, r.Tick, a.times.at(r.Time), r.Status)
	}
	a.writeNotices(w, r.Notices)
}
