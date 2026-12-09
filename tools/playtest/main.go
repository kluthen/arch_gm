// Command playtest is the playtest launcher (MS §16.3):
//
//	bin/playtest <scenario-id> [--games <n>] [--time-limit <duration>]
//
// It runs a blind playtest of one scenario: a Claude Code session with the
// playtester definition, playing on a server of its own, ended at the time
// limit; then it decides the verdict from the games' saves and live logs
// and writes them into scenarios/<id>/playtest/. It runs from the
// repository root and uses the bin/archgm built beside it; it is the only
// Claude-Code-specific code, and is not linked into archgm.
package main

// @spec-link [[req_playtest_launcher]]
// @spec-link [[specification_playtest_launch]]

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"syscall"

	"github.com/kluthen/arch_gm/internal/registry"
)

// Exit statuses: 0 the playtest's files written, whatever the verdict; 1
// a failure; 2 a usage error, before anything is created.
const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

// The flags' bounds and defaults.
const (
	minGames     = 3
	maxGames     = 5
	defaultGames = 5
)

// scenarioIDSyntax is a scenario id's syntax (MS §10.3).
var scenarioIDSyntax = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

// run is the command: its arguments read and checked, then the launch from
// the working directory, the repository root, with the archgm beside this
// program.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	o, ok := parseArgs(args, stderr)
	if !ok {
		return exitUsage
	}
	root, err := os.Getwd()
	if err == nil {
		o.Root = root
		o.Scenarios = filepath.Join(root, "scenarios")
		var exe string
		if exe, err = os.Executable(); err == nil {
			o.Archgm = filepath.Join(filepath.Dir(exe), "archgm")
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "playtest: %v\n", err)
		return exitFailure
	}
	if !scenarioFolder(o.Scenarios, o.ID) {
		fmt.Fprintf(stderr, "playtest: %q names no scenario: scenarios/%s/ needs scenario.yaml and %s\n", o.ID, o.ID, briefingFile)
		return exitUsage
	}
	o.Stdout, o.Stderr = stdout, stderr
	if err := launch(ctx, o); err != nil {
		fmt.Fprintf(stderr, "playtest: %v\n", err)
		return exitFailure
	}
	return exitOK
}

// parseArgs reads the scenario id and the flags, in any order.
func parseArgs(args []string, stderr io.Writer) (launchOptions, bool) {
	fs := flag.NewFlagSet("playtest", flag.ContinueOnError)
	fs.SetOutput(stderr)
	games := fs.Int("games", defaultGames, fmt.Sprintf("the games the playtester may play, %d to %d", minGames, maxGames))
	limit := fs.String("time-limit", "3h", "the playtest's real time, a duration as a scenario writes one (90m, 2h30m)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: playtest <scenario-id> [--games <n>] [--time-limit <duration>]")
		fs.PrintDefaults()
	}
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return launchOptions{}, false
		}
		if args = fs.Args(); len(args) == 0 {
			break
		}
		pos, args = append(pos, args[0]), args[1:]
	}
	usageError := func(format string, a ...any) (launchOptions, bool) {
		fmt.Fprintf(stderr, "playtest: "+format+"\n", a...)
		return launchOptions{}, false
	}
	if len(pos) != 1 {
		fs.Usage()
		return launchOptions{}, false
	}
	if !scenarioIDSyntax.MatchString(pos[0]) {
		return usageError("%q is not a scenario id", pos[0])
	}
	if *games < minGames || *games > maxGames {
		return usageError("--games %d: from %d to %d", *games, minGames, maxGames)
	}
	d, err := registry.ParseDuration(*limit)
	if err == nil && d <= 0 {
		err = fmt.Errorf("%q: a time limit is more than 0s", *limit)
	}
	if err != nil {
		return usageError("--time-limit: %v", err)
	}
	return launchOptions{ID: pos[0], Games: *games, TimeLimit: d}, true
}

// scenarioFolder reports whether scenarios/<id>/ holds scenario.yaml and
// briefing.md.
func scenarioFolder(scenarios, id string) bool {
	for _, name := range []string{"scenario.yaml", briefingFile} {
		if fi, err := os.Stat(filepath.Join(scenarios, id, name)); err != nil || !fi.Mode().IsRegular() {
			return false
		}
	}
	return true
}
