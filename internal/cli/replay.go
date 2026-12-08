package cli

// @spec-link [[api_replay_command]]
// @spec-link [[module_cli_commands]]
// @spec-link [[req_headless_tools]]
// @spec-link [[rule_replay_verifies_checkpoints]]
// @spec-link [[rule_replay_events_and_rerecord]]

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/version"
	"github.com/kluthen/arch_gm/internal/view"
)

var replayCommand = command{
	name:    "replay",
	usage:   "<save> [--verify] [--events] [--rerecord] [--view player|omniscient] [--json]",
	summary: "replay a save in full: verify it, list its events, or re-record it",
	run:     runReplay,
}

// runReplay replays the save in full through the session's one replay and
// prints the tick reached and, once the game has ended, its result in the
// view asked; --events prints the scenario events instead. --rerecord
// writes the save back in place with this engine's checkpoints and
// version. Exit status: 0 success, 1 a save refused or a divergence, 2
// usage or I/O error.
func runReplay(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	verify := fs.Bool("verify", false, "compare every checkpoint with the save's; fail at the first difference")
	events := fs.Bool("events", false, "list each scenario event with its tick and outcome")
	rerecord := fs.Bool("rerecord", false, "replay under this engine and write the save back with its checkpoints and version")
	viewName := fs.String("view", "player", "the result's view: player or omniscient")
	asJSON := fs.Bool("json", false, "print the documents instead of short text")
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
	path := pos[0]

	doc, err := save.ReadFile(path)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm replay: %v\n", err)
		if errors.Is(err, save.ErrInvalid) || errors.Is(err, save.ErrTooLarge) {
			return exitRejected
		}
		return exitUsage
	}
	s, err := session.Replay(registries(), doc, session.ReplayOptions{Verify: *verify, Rerecord: *rerecord})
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
func writeEvents(w io.Writer, s *session.Session, state view.Document) {
	now, err := time.Parse(time.RFC3339, state.Time)
	start := now.Add(-time.Duration(state.Tick) * time.Second)
	for _, ev := range s.Events() {
		at := ""
		if err == nil && ev.Outcome != sim.EventLeftOut {
			at = " (" + start.Add(time.Duration(ev.Tick)*time.Second).UTC().Format(time.RFC3339) + ")"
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
	}
	if r.Omniscient != nil {
		for _, sg := range r.Omniscient.Segments {
			fmt.Fprintf(w, "segment %s: satisfaction %g, bad-service customer-minutes %g\n",
				sg.ID, sg.Satisfaction, sg.BadServiceCustomerMinutes)
		}
	}
}
