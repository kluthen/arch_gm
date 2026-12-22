// Package httpapi is the HTTP transport of the live driver (MS §14.6): the
// routes of API version 1 over the games a live.Driver holds, their
// documents and refusals, the guards every request passes (Host and
// Origin, the body's media type, the server's mode) and the limits on
// every input, the state stream as server-sent events, and the browser
// UI's files beside /v1/ with their headers (MS §6). It sits above
// live, session and stream, below cli, never imports sim, and computes no
// game quantity.
package httpapi

// @spec-link [[req_http_api]]
// @spec-link [[rule_server_loopback_by_default]]
// @spec-link [[rule_author_mode_server]]
// @spec-link [[rule_playtest_mode_server]]

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/session"
)

// Config is a server's settings.
type Config struct {
	// Driver holds the games.
	Driver *live.Driver
	// Set is the registry set an author's scenario or save document is
	// read against: the driver's.
	Set *registry.Set
	// PublicAddr is the address clients reach the server at, host:port:
	// the Host and Origin headers are checked against it.
	PublicAddr string
	// Author turns on what only an author may do: the omniscient view, the
	// save, a game from a scenario document or a save.
	Author bool
	// Playtest, when set, is the one scenario a playtest server serves,
	// at most MaxGames games of it created, none deleted.
	Playtest string
	MaxGames int
	// Logf is the server's log; nil discards it.
	Logf func(format string, args ...any)
}

// The server's timeouts and header limit (MS §14.6).
const (
	ReadHeaderTimeout = 5 * time.Second
	ReadTimeout       = 30 * time.Second
	WriteTimeout      = 30 * time.Second
	IdleTimeout       = 120 * time.Second
	MaxHeaderBytes    = 64 << 10
)

// Server serves the API over a driver's games. It is an http.Handler.
type Server struct {
	cfg  Config
	mux  *http.ServeMux
	host hostCheck
	ui   uiFiles

	// The server's read and write timeouts, which wait extends by its own
	// timeout and the stream lifts (a test shortens them).
	readTimeout, writeTimeout time.Duration

	mu      sync.Mutex // serialises a playtest server's creations
	created int        // the games this server created

	shutting atomic.Bool
}

// New is a server over cfg's driver.
func New(cfg Config) *Server {
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}
	s := &Server{cfg: cfg, host: newHostCheck(cfg.PublicAddr), ui: builtUI(), readTimeout: ReadTimeout, writeTimeout: WriteTimeout}
	s.mux = s.routes()
	return s
}

// HTTPServer is the http.Server for the API on addr, with the server's
// timeouts and header limit.
// @spec-link [[api_http_server]]
func (s *Server) HTTPServer(addr string) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           s,
		ReadHeaderTimeout: ReadHeaderTimeout,
		ReadTimeout:       s.readTimeout,
		WriteTimeout:      s.writeTimeout,
		IdleTimeout:       IdleTimeout,
		MaxHeaderBytes:    MaxHeaderBytes,
	}
}

// Shutdown is the server's normal shutdown, on an interrupt or terminate
// signal: hs stops accepting connections; the driver shuts down, every
// running game left and saved with the reason shutdown and every open
// stream sent that speed message and closed; a request reaching a game
// from then on is refused shutting_down; the requests in flight finish
// within ctx.
// @spec-link [[api_http_server]]
func (s *Server) Shutdown(ctx context.Context, hs *http.Server) error {
	s.shutting.Store(true)
	done := make(chan error, 1)
	go func() { done <- hs.Shutdown(ctx) }()
	s.cfg.Driver.Shutdown()
	return <-done
}

// ServeHTTP runs the guards, then the route's handler; a path outside
// /v1/ is the UI's, except on a playtest server, and a GET or HEAD of it
// skips the Host and Origin check (MS §6: the UI's files are served at any
// address); a path no route matches is refused 404, a method the route
// does not take 405, both invalid_request.
// @spec-link [[api_http_server]]
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		p := recover()
		if p == nil {
			return
		}
		if p == http.ErrAbortHandler {
			panic(p) // the net/http signal to drop the connection
		}
		s.cfg.Logf("httpapi: %s %s: panic: %v\n%s", r.Method, r.URL.Path, p, debug.Stack())
		writeError(w, func(string, ...any) {}, fmt.Errorf("a handler panicked"))
	}()
	ui := s.servesUI(r)
	if !ui || r.Method != http.MethodGet && r.Method != http.MethodHead {
		if err := s.host.check(r); err != nil {
			writeError(w, s.cfg.Logf, err)
			return
		}
	}
	if ui {
		s.serveUI(w, r)
		return
	}
	h, pattern := s.mux.Handler(r)
	if pattern == "" {
		rec := &statusRecorder{header: http.Header{}}
		h.ServeHTTP(rec, r)
		if rec.status == http.StatusMethodNotAllowed {
			w.Header().Set("Allow", rec.header.Get("Allow"))
			writeError(w, s.cfg.Logf, &routeError{status: http.StatusMethodNotAllowed,
				err: refuseErr(codeInvalidRequest, "", r.URL.Path+" does not take "+r.Method)})
			return
		}
		writeError(w, s.cfg.Logf, &routeError{status: http.StatusNotFound,
			err: refuseErr(codeInvalidRequest, "", "no route is "+r.URL.Path)})
		return
	}
	if err := s.guard(r, pattern); err != nil {
		writeError(w, s.cfg.Logf, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, bodyCap(pattern, s.cfg.Author))
	s.mux.ServeHTTP(w, r)
}

// statusRecorder keeps the status the mux gives a request no route
// matches.
type statusRecorder struct {
	header http.Header
	status int
}

func (r *statusRecorder) Header() http.Header         { return r.header }
func (r *statusRecorder) Write(b []byte) (int, error) { return len(b), nil }
func (r *statusRecorder) WriteHeader(status int)      { r.status = status }

// The codes the server adds to the session's and the live driver's
// (rule_api_errors_have_stable_codes).
const (
	codeInvalidRequest = "invalid_request"
	codeInvalidParams  = session.CodeInvalidParams
	codeForbiddenOrig  = "forbidden_origin"
	codeAuthorOnly     = "author_only"
	codeViewForbidden  = "view_forbidden"
	codePlaytestLimit  = "playtest_limit"
	codeTooLarge       = "too_large"
	codeNoSuchGame     = "no_such_game"
	codeShuttingDown   = "shutting_down"
	codeInternalError  = "internal_error"
)

// statusOf is the HTTP status of a refusal's code.
func statusOf(code string) int {
	switch code {
	case codeInvalidRequest, codeInvalidParams, live.CodeInvalidSpeed, session.CodeInvalidCondition, session.CodeUnknownObservable:
		return http.StatusBadRequest
	case codeForbiddenOrig, codeAuthorOnly, codeViewForbidden, codePlaytestLimit:
		return http.StatusForbidden
	case codeNoSuchGame, session.CodeNoSuchRule, live.CodeNoSuchLease:
		return http.StatusNotFound
	case codeTooLarge:
		return http.StatusRequestEntityTooLarge
	case codeShuttingDown:
		return http.StatusServiceUnavailable
	case codeInternalError:
		return http.StatusInternalServerError
	}
	// The conflicts with the game's state: action_unavailable,
	// already_pending, not_joined, already_joined, speed_held, game_ended,
	// rule_exists, too_many_rules, not_firing.
	return http.StatusConflict
}

// refuseErr is a refusal with code, its path when it has one.
func refuseErr(code, path, message string) *session.Error {
	return &session.Error{Code: code, Path: path, Message: message}
}

// refuse is a refusal with code, its message formatted.
func refuse(code, path, format string, args ...any) error {
	return refuseErr(code, path, fmt.Sprintf(format, args...))
}

// routeError is a refusal whose status is not its code's: a path no route
// matches (404), a method a route does not take (405), a body that is not
// JSON (415).
type routeError struct {
	status int
	err    *session.Error
}

func (e *routeError) Error() string { return e.err.Error() }

// writeError writes err's document with its status: a session error by
// its code; the driver's ErrNoGame no_such_game and ErrShutdown
// shutting_down; a body over its cap too_large; anything else, a failure
// that is no refusal, internal_error, logged.
func writeError(w http.ResponseWriter, logf func(string, ...any), err error) {
	var re *routeError
	var se *session.Error
	var mb *http.MaxBytesError
	status := 0
	switch {
	case errors.As(err, &re):
		status, se = re.status, re.err
	case errors.As(err, &se):
	case errors.Is(err, live.ErrNoGame):
		se = refuseErr(codeNoSuchGame, "", "the server holds no such game")
	case errors.Is(err, live.ErrShutdown):
		se = refuseErr(codeShuttingDown, "", "the server is shutting down")
	case errors.As(err, &mb):
		se = refuseErr(codeTooLarge, "", fmt.Sprintf("the body is over its %d-byte limit", mb.Limit))
	default:
		logf("httpapi: internal error: %v", err)
		se = refuseErr(codeInternalError, "", "internal error: "+err.Error())
	}
	if status == 0 {
		status = statusOf(se.Code)
	}
	writeJSON(w, status, se)
}

// writeJSON writes document d with status.
func writeJSON(w http.ResponseWriter, status int, d any) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(d); err != nil {
		http.Error(w, `{"api":1,"code":"internal_error","message":"encoding the response"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(b.Bytes())
}
