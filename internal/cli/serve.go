package cli

// @spec-link [[rule_actor_follows_from_how_started]]
// @spec-link [[specification_server_data_directory]]
// @spec-link [[req_browser_ui]]

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"syscall"
	"time"

	"github.com/kluthen/arch_gm/internal/httpapi"
	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/webui"
)

var serveCommand = command{
	name: "serve",
	usage: "[--addr <host:port>] [--public-addr <host:port>] [--data <dir>] [--scenarios <dir>] " +
		"[--hardware <dir>] [--author] [--playtest <scenario-id> --max-games <n>]",
	summary: "serve the live games over the local HTTP API, and the browser UI",
	run:     runServe,
}

// PublicAddrEnv names the public address when --public-addr does not.
const PublicAddrEnv = "ARCHGM_PUBLIC_ADDR"

// shutdownGrace is how long a shutdown lets the requests in flight finish.
const shutdownGrace = 30 * time.Second

// serveOptions are serve's flags, checked.
type serveOptions struct {
	addr, public, data, scenarios string
	hardware                      string // the hardware catalogue directory
	author                        bool
	playtest                      string
	maxGames                      int
}

// scenarioIDSyntax is a scenario id's syntax (MS §10.3).
var scenarioIDSyntax = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

func runServe(c command, args []string, e *env) int {
	o, status, ok := serveFlags(c, args, e)
	if !ok {
		return status
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return serve(ctx, o, e, nil)
}

// serveFlags parses and checks serve's flags: a usage error, before
// anything is bound, for --author with --playtest, --playtest without
// --max-games of at least 1 or the other way round, or a --playtest id
// that names no scenario.
// @spec-link [[api_http_server]]
// @spec-link [[rule_author_mode_server]]
// @spec-link [[rule_playtest_mode_server]]
// @spec-link [[specification_hardware_directory]]
func serveFlags(c command, args []string, e *env) (serveOptions, int, bool) {
	fs := newFlags(c, e)
	var o serveOptions
	fs.StringVar(&o.addr, "addr", "127.0.0.1:8765", "the address to listen on; another than loopback prints a warning")
	fs.StringVar(&o.public, "public-addr", "", "the address clients reach the server at (default $"+PublicAddrEnv+", else the bound address)")
	fs.StringVar(&o.data, "data", ".archgm", "the server data directory")
	fs.StringVar(&o.scenarios, "scenarios", "scenarios", "the scenarios root")
	fs.StringVar(&o.hardware, "hardware", "hardware", "the hardware catalogue directory, read at every scenario load")
	fs.BoolVar(&o.author, "author", false, "serve what only an author may do: the omniscient view, saves, games from documents")
	fs.StringVar(&o.playtest, "playtest", "", "serve one scenario to a playtester, player access only")
	fs.IntVar(&o.maxGames, "max-games", 0, "with --playtest, the games it may create")
	if _, status, ok := authorArgs(fs, args, 0, 0); !ok {
		return o, status, false
	}
	usageError := func(format string, args ...any) (serveOptions, int, bool) {
		fmt.Fprintf(e.stderr, "archgm serve: "+format+"\n", args...)
		return o, exitUsage, false
	}
	switch {
	case o.author && o.playtest != "":
		return usageError("--author cannot be combined with --playtest")
	case o.playtest != "" && o.maxGames < 1:
		return usageError("--playtest needs --max-games of at least 1")
	case o.playtest == "" && o.maxGames != 0:
		return usageError("--max-games goes with --playtest only")
	}
	if o.playtest != "" {
		path := filepath.Join(o.scenarios, o.playtest, "scenario.yaml")
		if fi, err := os.Stat(path); !scenarioIDSyntax.MatchString(o.playtest) || err != nil || !fi.Mode().IsRegular() {
			return usageError("--playtest %q names no scenario under %s", o.playtest, o.scenarios)
		}
	}
	if o.public == "" {
		o.public = os.Getenv(PublicAddrEnv)
	}
	return o, exitOK, true
}

// serve opens the driver, binds o.addr and serves the API until ctx is
// done, then shuts down: no new connection, every running game left and
// saved with the reason shutdown, every open stream closed, the requests
// in flight finished. ready, when set, is told the bound address.
// @spec-link [[api_http_server]]
// @spec-link [[rule_no_ui_on_playtest_server]]
// @spec-link [[specification_hardware_directory]]
func serve(ctx context.Context, o serveOptions, e *env, ready func(addr string)) int {
	logger := log.New(e.stderr, "archgm serve: ", log.LstdFlags)
	d, err := live.Open(live.Options{Set: registries(), Scenarios: o.scenarios, Hardware: o.hardware, Data: o.data, Logf: logger.Printf})
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm serve: %v\n", err)
		return exitUsage
	}
	ln, err := net.Listen("tcp", o.addr)
	if err != nil {
		d.Shutdown()
		fmt.Fprintf(e.stderr, "archgm serve: %v\n", err)
		return exitUsage
	}
	bound := ln.Addr().String()
	if !loopback(bound) {
		fmt.Fprintf(e.stderr, "archgm serve: warning: listening on %s, not on loopback only: the server is reachable from other machines\n", bound)
	}
	public := o.public
	if public == "" {
		public = bound
	}
	s := httpapi.New(httpapi.Config{Driver: d, Set: registries(), PublicAddr: public, Author: o.author,
		Playtest: o.playtest, MaxGames: o.maxGames, Logf: logger.Printf})
	hs := s.HTTPServer(o.addr)
	hs.ErrorLog = logger
	served := make(chan error, 1)
	go func() { served <- hs.Serve(ln) }()
	if o.playtest == "" {
		fmt.Fprintln(e.stdout, uiLine(public))
	}
	fmt.Fprintf(e.stdout, "archgm serve: serving http://%s/v1 (listening on %s)\n", public, bound)
	if ready != nil {
		ready(bound)
	}
	select {
	case <-ctx.Done():
	case err := <-served:
		d.Shutdown()
		fmt.Fprintf(e.stderr, "archgm serve: %v\n", err)
		return exitUsage
	}
	grace, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	if err := s.Shutdown(grace, hs); err != nil {
		logger.Printf("shutdown: %v", err)
	}
	if err := <-served; err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Printf("%v", err)
	}
	fmt.Fprintln(e.stdout, "archgm serve: stopped")
	return exitOK
}

// uiLine is the line naming the address to open the UI at, public being
// the server's public address; a playtest server serves no UI and prints
// none.
func uiLine(public string) string {
	line := "archgm serve: open http://" + public + "/ in a browser to play"
	if !webui.Built {
		line += " (the UI is not built: run make build)"
	}
	return line
}

// loopback reports whether address addr is a loopback one.
// @spec-link [[rule_server_loopback_by_default]]
func loopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
