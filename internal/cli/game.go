package cli

// @spec-link [[api_player_client]]
// @spec-link [[req_player_cli]]
// @spec-link [[rule_player_only_mode]]
// @spec-link [[req_blocking_wait]]
// @spec-link [[rule_denials_visible_but_blocked]]

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/client"
	"github.com/kluthen/arch_gm/internal/httpapi"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// The player commands are a thin client of the server (MS §14.5): each is
// one request through internal/client, preceded by one games listing when
// the game is not named. They hold no game state and write no file. The
// alert command is in game_alert.go.

// The environment variables of the player commands.
const (
	ServerEnv = "ARCHGM_SERVER" // the server's base URL
	GameEnv   = "ARCHGM_GAME"   // the game's id
)

// gameCall is one run of a player command: its flags, the client of the
// server it resolved, and how it prints.
type gameCall struct {
	c        command
	e        *env
	fs       *flag.FlagSet
	server   *string
	game     *string // nil for new and list, which name no game
	asJSON   *bool
	cl       *client.Client
	jsonSeen bool // --json, as the guard reads it before the flags are parsed
}

// newGameCall is a call of command c with the flags every player command
// takes: --server and --json, and --game when the command acts on a game.
func newGameCall(c command, e *env, onGame bool) *gameCall {
	g := &gameCall{c: c, e: e, fs: newFlags(c, e)}
	g.server = g.fs.String("server", "", "the server's base URL, http://host:port (default $"+ServerEnv+", else "+client.DefaultServer+")")
	if onGame {
		g.game = g.fs.String("game", "", "the game's id (default $"+GameEnv+", else the server's only unfinished game)")
	}
	g.asJSON = g.fs.Bool("json", false, "print the API's documents instead of short text")
	return g
}

// parse checks player-only mode on the raw command line, parses it with
// from least to most arguments, and resolves the server. ok false means
// the command is over with status, before any request.
func (g *gameCall) parse(args []string, least, most int) (pos []string, status int, ok bool) {
	if refused, json := g.playerOnlyGuard(args); refused != "" {
		g.jsonSeen = json
		return nil, g.refused(&session.Error{Code: codeForbiddenForPlayer, Message: refused}), false
	}
	pos, status, ok = authorArgs(g.fs, args, least, most)
	if !ok {
		return nil, status, false
	}
	base := *g.server
	if base == "" {
		base = os.Getenv(ServerEnv)
	}
	if base == "" {
		base = client.DefaultServer
	}
	cl, err := client.New(base)
	if err != nil {
		fmt.Fprintf(g.e.stderr, "archgm %s: %v\n", g.c.fullName(), err)
		return nil, exitUsage, false
	}
	g.cl = cl
	return pos, exitOK, true
}

// playerOnlyGuard reads the raw command line under player-only mode,
// whatever else it says (api_player_client): --server is refused, so is
// --view omniscient, and so is a missing ARCHGM_SERVER, rather than the
// default address. It returns why, "" when nothing is refused, and
// whether --json was given.
func (g *gameCall) playerOnlyGuard(args []string) (refused string, asJSON bool) {
	if !playerOnly() {
		return "", false
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			continue
		}
		name, value, hasValue := strings.Cut(strings.TrimLeft(a, "-"), "=")
		switch name {
		case "server":
			refused = "a player may not name the server: it is $" + ServerEnv + "'s"
		case "view":
			if !hasValue && i+1 < len(args) {
				value = args[i+1]
			}
			if value == "omniscient" && refused == "" {
				refused = "a player may not ask for the omniscient view"
			}
		case "json":
			asJSON = !hasValue || value == "true" || value == "1"
		}
	}
	if refused == "" && os.Getenv(ServerEnv) == "" {
		refused = "$" + ServerEnv + " is not set, and a player reaches no server but the one it was given"
	}
	return refused, asJSON
}

// gameID is the game the command acts on: --game, else ARCHGM_GAME, else
// the server's only unfinished game, read from one listing. None or
// several is a usage error naming them, with no other request sent.
func (g *gameCall) gameID(ctx context.Context) (string, int, bool) {
	if *g.game != "" {
		return *g.game, exitOK, true
	}
	if id := os.Getenv(GameEnv); id != "" {
		return id, exitOK, true
	}
	l, err := g.cl.List(ctx)
	if err != nil {
		return "", g.fail(err), false
	}
	var open []string
	for _, x := range l.Games {
		if x.Status != "ended" {
			open = append(open, x.ID)
		}
	}
	switch len(open) {
	case 1:
		return open[0], exitOK, true
	case 0:
		fmt.Fprintf(g.e.stderr, "archgm %s: %s has no unfinished game: pass --game <id>\n", g.c.fullName(), g.cl.Base())
	default:
		fmt.Fprintf(g.e.stderr, "archgm %s: %s has several unfinished games, %s: pass --game <id>\n",
			g.c.fullName(), g.cl.Base(), strings.Join(open, ", "))
	}
	return "", exitUsage, false
}

// fail reports a failed request: a refusal (status 1) with its code, its
// document with --json, and a game_ended refusal's result in text; a
// transport failure (status 2).
func (g *gameCall) fail(err error) int {
	var se *session.Error
	if errors.As(err, &se) {
		return g.refused(se)
	}
	fmt.Fprintf(g.e.stderr, "archgm %s: %v\n", g.c.fullName(), err)
	return exitUsage
}

// refused reports a refusal, the server's or the guard's: status 1.
func (g *gameCall) refused(se *session.Error) int {
	fmt.Fprintf(g.e.stderr, "archgm %s: %v\n", g.c.fullName(), se)
	if g.json() {
		if status := printJSON(g.c, g.e, se); status != exitOK {
			return status
		}
	} else if se.Result != nil {
		writeResultIn(g.e.stdout, nil, *se.Result)
	}
	return exitRejected
}

func (g *gameCall) json() bool { return g.jsonSeen || (g.asJSON != nil && *g.asJSON) }

// print prints document d with --json, else its text.
func (g *gameCall) print(d any, text func(w io.Writer)) int {
	if g.json() {
		return printJSON(g.c, g.e, d)
	}
	text(g.e.stdout)
	return exitOK
}

// onGame parses the command line, resolves the game and runs do on it.
func (g *gameCall) onGame(args []string, least, most int, do func(ctx context.Context, id string, pos []string) int) int {
	pos, status, ok := g.parse(args, least, most)
	if !ok {
		return status
	}
	ctx := context.Background()
	id, status, ok := g.gameID(ctx)
	if !ok {
		return status
	}
	return do(ctx, id, pos)
}

var gameNewCommand = command{
	group:   "game",
	name:    "new",
	usage:   "[<scenario-id>] [--server <url>] [--json]",
	summary: "create a game and print its id (no id: a playtest server's scenario)",
	run:     runGameNew,
}

func runGameNew(c command, args []string, e *env) int {
	g := newGameCall(c, e, false)
	pos, status, ok := g.parse(args, 0, 1)
	if !ok {
		return status
	}
	scenario := ""
	if len(pos) == 1 {
		scenario = pos[0]
	}
	ref, err := g.cl.Create(context.Background(), scenario)
	if err != nil {
		return g.fail(err)
	}
	return g.print(ref, func(w io.Writer) { fmt.Fprintln(w, ref.ID) })
}

var gameListCommand = command{
	group:   "game",
	name:    "list",
	usage:   "[--server <url>] [--json]",
	summary: "list the server's games",
	run:     runGameList,
}

func runGameList(c command, args []string, e *env) int {
	g := newGameCall(c, e, false)
	if _, status, ok := g.parse(args, 0, 0); !ok {
		return status
	}
	l, err := g.cl.List(context.Background())
	if err != nil {
		return g.fail(err)
	}
	return g.print(l, func(w io.Writer) {
		for _, x := range l.Games {
			fmt.Fprintf(w, "%s: %s (%s), %s at tick %d, %s", x.ID, x.Scenario.ID, x.Scenario.Title, x.Status, x.Tick, x.Time)
			if x.Outcome != nil && x.Reason != nil {
				fmt.Fprintf(w, ", %s (%s)", *x.Outcome, *x.Reason)
			}
			fmt.Fprintln(w)
		}
	})
}

// writeStatus prints the game as it stands after join, leave or a speed
// change.
func writeStatus(w io.Writer, s httpapi.GameStatus) {
	fmt.Fprintf(w, "game %s: %s at x%s (achieved x%s), tick %d, %s\n", s.ID, s.Status, s.Speed.Target,
		strconv.FormatFloat(s.Speed.Achieved, 'f', -1, 64), s.Tick, s.Time)
}

var gameJoinCommand = command{
	group:   "game",
	name:    "join",
	usage:   "[--server <url>] [--game <id>] [--json]",
	summary: "join the game: its clock starts, or resumes, at x1",
	run:     runGameJoin,
}

func runGameJoin(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	return g.onGame(args, 0, 0, func(ctx context.Context, id string, _ []string) int {
		s, err := g.cl.Join(ctx, id)
		if err != nil {
			return g.fail(err)
		}
		return g.print(s, func(w io.Writer) { writeStatus(w, s) })
	})
}

var gameLeaveCommand = command{
	group:   "game",
	name:    "leave",
	usage:   "[--server <url>] [--game <id>] [--json]",
	summary: "leave the game: its clock stops where it is",
	run:     runGameLeave,
}

func runGameLeave(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	return g.onGame(args, 0, 0, func(ctx context.Context, id string, _ []string) int {
		s, err := g.cl.Leave(ctx, id)
		if err != nil {
			return g.fail(err)
		}
		return g.print(s, func(w io.Writer) { writeStatus(w, s) })
	})
}

var gameSpeedCommand = command{
	group:   "game",
	name:    "speed",
	usage:   "1|10|100|1000|10000|max [--until <instant>|month-end] [--server <url>] [--game <id>] [--json]",
	summary: "set the game's speed; max runs until a bound",
	run:     runGameSpeed,
}

func runGameSpeed(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	until := g.fs.String("until", "", "with max: an RFC 3339 UTC instant, or month-end")
	return g.onGame(args, 1, 1, func(ctx context.Context, id string, pos []string) int {
		s, err := g.cl.Speed(ctx, id, pos[0], *until)
		if err != nil {
			return g.fail(err)
		}
		return g.print(s, func(w io.Writer) { writeStatus(w, s) })
	})
}

var gameWaitCommand = command{
	group:   "game",
	name:    "wait",
	usage:   "[--timeout <duration>] [--since <tick>] [--server <url>] [--game <id>] [--json]",
	summary: "block until an alert, an offer, the game's end, a run-until bound, a stop, or the timeout",
	run:     runGameWait,
}

func runGameWait(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	timeoutText := g.fs.String("timeout", "", "the real-time timeout, as 90s or 4m (default 60s, at most 300s)")
	var since *int64
	g.fs.Func("since", "the game tick to report from (default: where the previous wait returned)", func(text string) error {
		n, err := strconv.ParseInt(text, 10, 64)
		if err != nil || n < 0 {
			return fmt.Errorf("%q is not a tick", text)
		}
		since = &n
		return nil
	})
	return g.onGame(args, 0, 0, func(ctx context.Context, id string, _ []string) int {
		var timeout time.Duration
		if *timeoutText != "" {
			d, err := registry.ParseDuration(*timeoutText)
			if err != nil {
				fmt.Fprintf(e.stderr, "archgm %s: --timeout: %v\n", c.fullName(), err)
				return exitUsage
			}
			timeout = d
		}
		d, err := g.cl.Wait(ctx, id, timeout, since)
		if err != nil {
			return g.fail(err)
		}
		return g.print(d, func(w io.Writer) { writeWait(w, d) })
	})
}

// writeWait prints a wait's return: why, where the game stands, the
// alerts firing, and the alert changes and notices since its since.
func writeWait(w io.Writer, d httpapi.WaitDocument) {
	fmt.Fprintf(w, "%s at tick %d, %s: %s at x%s (since tick %d)\n", d.Reason, d.Tick, d.Time, d.Status, d.Speed.Target, d.Since)
	writeAlerts(w, d.Alerts)
	for _, ch := range d.AlertChanges {
		fmt.Fprintf(w, "alert change at tick %d, %s: %s %s (%s)\n", ch.Tick, ch.Time, ch.Rule, ch.State, ch.Condition)
	}
	writeNotices(w, nil, d.Notices)
}

var gameStateCommand = command{
	group:   "game",
	name:    "state",
	usage:   "[--view player|omniscient] [--server <url>] [--game <id>] [--json]",
	summary: "print the game's state in a view",
	run:     runGameState,
}

func runGameState(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	viewName := g.fs.String("view", "player", "the view: player or omniscient")
	return g.onGame(args, 0, 0, func(ctx context.Context, id string, _ []string) int {
		v, err := view.Parse(*viewName)
		if err != nil {
			fmt.Fprintf(e.stderr, "archgm %s: --view: %v\n", c.fullName(), err)
			return exitUsage
		}
		d, err := g.cl.State(ctx, id, v)
		if err != nil {
			return g.fail(err)
		}
		var sig signals
		if !g.json() {
			sig, err = readSignals(d, func(name string, from, to time.Time) (httpapi.History, error) {
				return g.cl.History(ctx, id, name, from.Format(time.RFC3339), to.Format(time.RFC3339))
			})
			if err != nil {
				return g.fail(err)
			}
		}
		return g.print(d, func(w io.Writer) { writeState(w, zonesOf(d.Segments), d, sig) })
	})
}

var gameActionsCommand = command{
	group:   "game",
	name:    "actions",
	usage:   "[--server <url>] [--game <id>] [--json]",
	summary: "list the actions available now",
	run:     runGameActions,
}

func runGameActions(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	return g.onGame(args, 0, 0, func(ctx context.Context, id string, _ []string) int {
		l, err := g.cl.Actions(ctx, id)
		if err != nil {
			return g.fail(err)
		}
		return g.print(l, func(w io.Writer) { writeActions(w, l) })
	})
}

var gameActCommand = command{
	group:   "game",
	name:    "act",
	usage:   "<kind> [<target>] [--param k=v]... [--server <url>] [--game <id>] [--json]",
	summary: "submit an action for the tick the game is at",
	run:     runGameAct,
}

func runGameAct(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	ps := params{}
	g.fs.Var(ps, "param", "a parameter, k=v, read as JSON when it parses, else a string; repeat for each")
	return g.onGame(args, 1, 2, func(ctx context.Context, id string, pos []string) int {
		target := ""
		if len(pos) == 2 {
			target = pos[1]
		}
		n, err := g.cl.Act(ctx, id, pos[0], target, ps)
		if err != nil {
			return g.fail(err)
		}
		return accepted(c, e, g.json(), n.Tick)
	})
}

var gameHistoryCommand = command{
	group:   "game",
	name:    "history",
	usage:   "<observable> [--from <instant>] [--to <instant>] [--server <url>] [--game <id>] [--json]",
	summary: "print a player observable's minute samples",
	run:     runGameHistory,
}

func runGameHistory(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	from := g.fs.String("from", "", "the first instant, RFC 3339 UTC (default: the game's start)")
	to := g.fs.String("to", "", "the instant after the last, RFC 3339 UTC (default: the game's time)")
	return g.onGame(args, 1, 1, func(ctx context.Context, id string, pos []string) int {
		h, err := g.cl.History(ctx, id, pos[0], *from, *to)
		if err != nil {
			return g.fail(err)
		}
		return g.print(h, func(w io.Writer) { writeHistory(w, nil, h) })
	})
}

var gameNoticesCommand = command{
	group:   "game",
	name:    "notices",
	usage:   "[--since <tick>] [--server <url>] [--game <id>] [--json]",
	summary: "print the notices emitted at or after a tick",
	run:     runGameNotices,
}

func runGameNotices(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	since := g.fs.Int64("since", 0, "the first tick")
	return g.onGame(args, 0, 0, func(ctx context.Context, id string, _ []string) int {
		d, err := g.cl.Notices(ctx, id, *since)
		if err != nil {
			return g.fail(err)
		}
		return g.print(d, func(w io.Writer) {
			writeNotices(w, nil, d.Notices)
			writeNextSince(w, d.Tick)
		})
	})
}

var gameLedgerCommand = command{
	group:   "game",
	name:    "ledger",
	usage:   "[--since <tick>] [--server <url>] [--game <id>] [--json]",
	summary: "print the cash entries booked at or after a tick",
	run:     runGameLedger,
}

func runGameLedger(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	since := g.fs.Int64("since", 0, "the first tick")
	return g.onGame(args, 0, 0, func(ctx context.Context, id string, _ []string) int {
		d, err := g.cl.Ledger(ctx, id, *since)
		if err != nil {
			return g.fail(err)
		}
		return g.print(d, func(w io.Writer) {
			writeLedger(w, nil, d.Ledger)
			writeNextSince(w, d.Tick)
		})
	})
}

// writeNextSince prints a journal's tick as the next read's --since:
// nothing is missed or read twice (MS §14.6).
func writeNextSince(w io.Writer, tick int64) {
	fmt.Fprintf(w, "next --since %d\n", tick)
}

var gameResultCommand = command{
	group:   "game",
	name:    "result",
	usage:   "[--server <url>] [--game <id>] [--json]",
	summary: "print the end-of-game result; none while the game runs",
	run:     runGameResult,
}

// runGameResult prints the result once the game has ended; before, there
// is none: null with --json, a line saying so otherwise, and status 0.
func runGameResult(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	return g.onGame(args, 0, 0, func(ctx context.Context, id string, _ []string) int {
		r, err := g.cl.Result(ctx, id, view.Player)
		if err != nil {
			return g.fail(err)
		}
		if r == nil {
			return g.print(nil, func(w io.Writer) { fmt.Fprintln(w, "no result: the game has not ended") })
		}
		return g.print(r, func(w io.Writer) { writeResultIn(w, nil, *r) })
	})
}
