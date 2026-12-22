package httpapi

// @test-link [[rule_server_reloads_unfinished_games]]

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/session"
)

// panicObserver panics when the game attaches it, on the game's goroutine.
type panicObserver struct{}

func (panicObserver) Attach(*session.Session, live.State)  { panic("injected") }
func (panicObserver) Tick(*session.Session)                {}
func (panicObserver) Change(*session.Session, live.Change) {}
func (panicObserver) Batch(*session.Session, live.Batch)   {}
func (panicObserver) Done() bool                           { return false }

// A game that panics answers internal_error to every request, the one that
// was running included, leaves the listing, goes on being deletable, and
// leaves the other game and the server running (ISS-009).
// @test-link [[api_http_server]]
func TestFailedGameAnswersInternalError(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	bad, good := h.create(), h.create()
	h.ok(http.StatusOK, "POST", "/v1/games/"+bad+"/join", nil)
	h.ok(http.StatusOK, "POST", "/v1/games/"+good+"/join", nil)

	if err := h.d.Game(bad).Observe(panicObserver{}); !errors.Is(err, live.ErrFailed) {
		t.Fatalf("the request that panicked: %v", err)
	}
	for _, r := range []struct{ method, path string }{
		{"GET", "/v1/games/" + bad}, {"POST", "/v1/games/" + bad + "/join"},
		{"GET", "/v1/games/" + bad + "/notices"}, {"GET", "/v1/games/" + bad + "/wait?timeout=1s"},
	} {
		h.refused(http.StatusInternalServerError, "internal_error", "", r.method, r.path, nil)
	}
	d := h.ok(http.StatusOK, "GET", "/v1/games", nil)
	if gs := d["games"].([]any); len(gs) != 1 || gs[0].(map[string]any)["id"] != good {
		t.Fatalf("the listing: %v", d)
	}
	h.ok(http.StatusOK, "GET", "/v1/games/"+good, nil)

	save := live.SavePath(h.data, bad)
	if _, err := os.Stat(save); err != nil {
		t.Fatalf("the failed game's save: %v", err)
	}
	h.ok(http.StatusOK, "DELETE", "/v1/games/"+bad, nil)
	if _, err := os.Stat(save); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the save after the deletion: %v", err)
	}
	h.refused(http.StatusNotFound, "no_such_game", "", "GET", "/v1/games/"+bad, nil)
}

// A handler that panics answers internal_error, and the server serves the
// next request.
// @test-link [[api_http_server]]
func TestHandlerPanicAnswersInternalError(t *testing.T) {
	h := newHarness(t, Config{}, func(s *Server) {
		mux := http.NewServeMux()
		mux.HandleFunc("GET /v1/games", func(http.ResponseWriter, *http.Request) { panic("injected") })
		mux.HandleFunc("GET /v1/scenarios", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
		s.mux = mux
	})
	h.refused(http.StatusInternalServerError, "internal_error", "", "GET", "/v1/games", nil)
	if r := h.request("GET", "/v1/scenarios", nil); r.status != http.StatusOK {
		t.Fatalf("the next request: %d %s", r.status, r.body)
	}
	h.logs.mu.Lock()
	defer h.logs.mu.Unlock()
	if !strings.Contains(strings.Join(h.logs.lines, "\n"), "panic") {
		t.Fatalf("the panic was not logged: %v", h.logs.lines)
	}
}
