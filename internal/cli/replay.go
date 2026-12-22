package cli

// @spec-link [[req_headless_tools]]

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/stream"
	"github.com/kluthen/arch_gm/internal/version"
	"github.com/kluthen/arch_gm/internal/view"
)

// @spec-link [[api_replay_command]]
// @spec-link [[module_cli_commands]]
var replayCommand = command{
	name:    "replay",
	usage:   "<save> [--verify] [--events] [--rerecord] [--stream <out.ndjson>] [--cadence <duration>] [--view player|omniscient] [--json]",
	summary: "replay a save in full: verify it, list its events, re-record it, or write its state stream",
	run:     runReplay,
}

// runReplay replays the save in full through the session's one replay and
// prints the tick reached and, once the game has ended, its result in the
// view asked; --events prints the scenario events instead. --rerecord
// writes the save back in place with this engine's checkpoints and
// version. --stream writes the headless state stream of the same replay,
// in the view asked at --cadence of game time, as NDJSON, and leaves the
// rest of the output as it is. Exit status: 0 success, 1 a save refused or
// a divergence, 2 usage or I/O error.
// @spec-link [[api_replay_command]]
// @spec-link [[rule_replay_verifies_checkpoints]]
// @spec-link [[rule_replay_events_and_rerecord]]
// @spec-link [[rule_stream_cadence]]
func runReplay(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	verify := fs.Bool("verify", false, "compare every checkpoint with the save's; fail at the first difference")
	events := fs.Bool("events", false, "list each scenario event with its tick and outcome")
	rerecord := fs.Bool("rerecord", false, "replay under this engine and write the save back with its checkpoints and version")
	viewName := fs.String("view", "player", "the result's view: player or omniscient")
	asJSON := fs.Bool("json", false, "print the documents instead of short text")
	streamOut := fs.String("stream", "", "write the state stream, as NDJSON, to this file")
	cadenceText := fs.String("cadence", "", "the stream's frame cadence, in game time (90s, 1h30m); 1m by default")
	pos, err := parseBenchArgs(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if len(pos) != 1 {
		fs.Usage()
		return exitUsage
	}
	if *verify && *rerecord {
		fmt.Fprintln(e.stderr, "archgm replay: --rerecord and --verify exclude each other")
		return exitUsage
	}
	v, err := view.Parse(*viewName)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm replay: --view: %v\n", err)
		return exitUsage
	}
	cadence := stream.DefaultCadence
	if *cadenceText != "" {
		if *streamOut == "" {
			fmt.Fprintln(e.stderr, "archgm replay: --cadence goes with --stream")
			return exitUsage
		}
		if cadence, err = registry.ParseDuration(*cadenceText); err == nil && cadence < time.Second {
			err = fmt.Errorf("%q: a cadence is at least 1s", *cadenceText)
		}
		if err != nil {
			fmt.Fprintf(e.stderr, "archgm replay: --cadence: %v\n", err)
			return exitUsage
		}
	}
	path := pos[0]

	doc, err := save.ReadFile(path)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm replay: %v\n", err)
		if errors.Is(err, save.ErrInvalid) || errors.Is(err, save.ErrTooLarge) {
			return exitRejected
		}
		return exitUsage
	}
	opt := session.ReplayOptions{Verify: *verify, Rerecord: *rerecord}
	var s *session.Session
	if *streamOut != "" {
		s, err = replayStream(doc, opt, v, cadence, *streamOut)
	} else {
		s, err = session.Replay(registries(), doc, opt)
	}
	if werr := (*streamWriteError)(nil); errors.As(err, &werr) {
		fmt.Fprintf(e.stderr, "archgm replay: --stream: %v\n", werr.err)
		return exitUsage
	}
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm replay: %s: %v\n", path, err)
		return exitRejected
	}
	if *rerecord {
		if err := save.WriteFile(path, s.Save()); err != nil {
			fmt.Fprintf(e.stderr, "archgm replay: %v\n", err)
			return exitUsage
		}
	}

	if *asJSON {
		var out any
		if *events {
			out = eventsDocument(s)
		} else if r, ok := s.Result(v); ok {
			out = r
		}
		data, err := encodeDocument(out)
		if err == nil {
			_, err = e.stdout.Write(data)
		}
		if err != nil {
			fmt.Fprintf(e.stderr, "archgm replay: %v\n", err)
			return exitUsage
		}
		return exitOK
	}

	state := s.State(v)
	fmt.Fprintf(e.stdout, "replayed to tick %d, %s: %s\n", state.Tick, state.Time, state.Status)
	switch {
	case *verify:
		fmt.Fprintf(e.stdout, "verified: %d checkpoints match the recording\n", len(doc.Checkpoints))
	case *rerecord:
		fmt.Fprintf(e.stdout, "re-recorded with archgm %s: %d checkpoints written to %s\n",
			version.EngineVersion, len(s.Save().Checkpoints), path)
	}
	if *events {
		writeEvents(e.stdout, s, state)
		return exitOK
	}
	if r, ok := s.Result(v); ok {
		writeResult(e.stdout, r)
	}
	return exitOK
}

// streamWriteError is the stream file that could not be written.
type streamWriteError struct{ err error }

func (e *streamWriteError) Error() string { return e.err.Error() }

// replayStream replays doc once with opt, writing its headless stream to
// out: into a temporary file beside it, renamed over out once the replay
// has succeeded, and removed otherwise.
// @spec-link [[specification_state_stream]]
func replayStream(doc *save.Document, opt session.ReplayOptions, v view.View, cadence time.Duration, out string) (*session.Session, error) {
	f, err := os.CreateTemp(filepath.Dir(out), "."+filepath.Base(out)+".*.tmp")
	if err != nil {
		return nil, &streamWriteError{err}
	}
	defer os.Remove(f.Name()) // gone once renamed
	defer f.Close()
	w := bufio.NewWriter(f)
	s, err := stream.Headless(registries(), doc, opt, v, cadence, func(m stream.Message) error {
		return stream.WriteNDJSON(w, m)
	})
	if s == nil {
		return nil, err
	}
	if err == nil {
		err = w.Flush()
	}
	if err == nil {
		err = f.Close()
	}
	if err == nil {
		err = os.Rename(f.Name(), out)
	}
	if err != nil {
		return nil, &streamWriteError{err}
	}
	return s, nil
}

// encodeDocument is a document as archgm prints it: indented by two
// spaces, HTML escaping off, a final newline; a nil document is null.
func encodeDocument(d any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(d); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// replayEvent is one scenario event as --events --json lists it.
type replayEvent struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Tick    int64  `json:"tick"`
	Outcome string `json:"outcome"`
}

func eventsDocument(s *session.Session) []replayEvent {
	out := []replayEvent{}
	for _, ev := range s.Events() {
		out = append(out, replayEvent{ID: ev.ID, Kind: ev.Kind, Target: ev.Target, Tick: ev.Tick, Outcome: ev.Outcome.String()})
	}
	return out
}

// writeEvents lists the events, one a line: id, kind, target, drawn tick
// and its instant, outcome.
// @spec-link [[rule_replay_events_and_rerecord]]
func writeEvents(w io.Writer, s *session.Session, state view.Document) {
	now, err := time.Parse(time.RFC3339, state.Time)
	start := calendar.Instant(now, -state.Tick)
	for _, ev := range s.Events() {
		at := ""
		if err == nil && ev.Outcome != sim.EventLeftOut {
			at = " (" + registry.InstantText(calendar.Instant(start, ev.Tick)) + ")"
		}
		fmt.Fprintf(w, "event %s: %s on %s at tick %d%s: %s\n", ev.ID, ev.Kind, ev.Target, ev.Tick, at, ev.Outcome)
	}
}

// writeResult prints the result in short text.
func writeResult(w io.Writer, r session.Result) {
	fmt.Fprintf(w, "result: %s (%s) at %s\n", r.Outcome, r.Reason, r.End)
	fmt.Fprintf(w, "cash %s, lowest balance %s, unbilled %s\n", r.Cash, r.LowestBalance, r.Unbilled)
	for _, o := range r.Objectives {
		fmt.Fprintf(w, "objective %d, %s: %s\n", o.Index, o.Kind, o.Status)
	}
	for _, sg := range r.Segments {
		fmt.Fprintf(w, "segment %s: %d to %d customers (won %d, lost unhappy %d, lost otherwise %d), MRR %s to %s\n",
			sg.ID, sg.CustomersStart, sg.CustomersEnd, sg.Won, sg.LostUnhappy, sg.LostOther, sg.MRRStart, sg.MRREnd)
		if sg.Accounts != nil {
			for _, a := range *sg.Accounts {
				cause := ""
				if a.Cause != "" {
					cause = " (" + a.Cause + ")"
				}
				fmt.Fprintf(w, "account %s/%s: %s%s\n", sg.ID, a.ID, a.Outcome, cause)
			}
		}
	}
	writeOutcomes(w, localTimes{}, r.RestoreOutcomes)
	if r.Omniscient != nil {
		for _, sg := range r.Omniscient.Segments {
			fmt.Fprintf(w, "segment %s: satisfaction %g, bad-service customer-minutes %g\n",
				sg.ID, sg.Satisfaction, sg.BadServiceCustomerMinutes)
		}
	}
}
