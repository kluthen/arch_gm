package httpapi

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// listed is the game's entry in the listing.
func (h *harness) listed(id string) map[string]any {
	h.t.Helper()
	for _, e := range h.ok(http.StatusOK, "GET", "/v1/games", nil)["games"].([]any) {
		if g := e.(map[string]any); g["id"] == id {
			return g
		}
	}
	h.t.Fatalf("%s is not listed", id)
	return nil
}

// A join with {"lease": true} answers a lease id, and the listing gives
// leased; a stream opened with it holds it, one with another id is
// refused no_such_lease before it opens and the game is unchanged; a leave
// ends the lease. A join without a body, or with lease false, has none.
//
// @test-link [[specification_join_lease]]
// @test-link [[rule_join_lease]]
// @test-link [[api_http_server]]
func TestJoinLease(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	id := h.create()
	if g := h.listed(id); g["leased"] != false {
		t.Fatalf("a new game: %v", g)
	}
	d := h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", map[string]any{"lease": true})
	lease, _ := d["lease"].(string)
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(lease) || d["status"] != "running" {
		t.Fatalf("the leased join's answer: %v", d)
	}
	if g := h.listed(id); g["leased"] != true {
		t.Fatalf("a leased game: %v", g)
	}

	s := h.openStream("/v1/games/" + id + "/stream?lease=" + lease)
	if e, err := s.next(); err != nil || e.name != "hello" {
		t.Fatalf("the leased stream's first event: %+v %v", e, err)
	}
	second := h.openStream("/v1/games/" + id + "/stream?lease=" + lease)
	second.resp.Body.Close()
	h.refused(http.StatusNotFound, "no_such_lease", "lease", "GET", "/v1/games/"+id+"/stream?lease="+strings.Repeat("0", 32), nil)
	h.refused(http.StatusNotFound, "no_such_lease", "lease", "GET", "/v1/games/"+id+"/stream?lease=", nil)
	if g := h.listed(id); g["leased"] != true || g["status"] != "running" {
		t.Fatalf("after a refused stream: %v", g)
	}
	s.resp.Body.Close()

	if d := h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/leave", nil); d["lease"] != nil {
		t.Fatalf("the leave's answer: %v", d)
	}
	if g := h.listed(id); g["leased"] != false {
		t.Fatalf("after the leave: %v", g)
	}
	h.refused(http.StatusNotFound, "no_such_lease", "lease", "GET", "/v1/games/"+id+"/stream?lease="+lease, nil)

	// v0.1's join, with no body; then lease false.
	if d := h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", nil); d["lease"] != nil || d["status"] != "running" {
		t.Fatalf("a join without a body: %v", d)
	}
	h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/leave", nil)
	if d := h.ok(http.StatusOK, "POST", "/v1/games/"+id+"/join", map[string]any{"lease": false}); d["lease"] != nil {
		t.Fatalf("a join with lease false: %v", d)
	}
	if g := h.listed(id); g["leased"] != false {
		t.Fatalf("joined without a lease: %v", g)
	}
	h.refused(http.StatusConflict, "already_joined", "", "POST", "/v1/games/"+id+"/join", map[string]any{"lease": true})
	if g := h.listed(id); g["leased"] != false {
		t.Fatalf("after a refused leased join: %v", g)
	}
	h.openStream("/v1/games/" + id + "/stream").resp.Body.Close() // a stream without the parameter holds nothing
}

// A join's body is checked: lease neither true nor false is refused with
// its path, any other field, a body that is not JSON or not sent as JSON
// is refused, and the game stays unjoined.
//
// @test-link [[specification_join_lease]]
// @test-link [[api_http_server]]
func TestJoinBodyRefusals(t *testing.T) {
	h := newHarness(t, Config{}, nil)
	id := h.create()
	join := "/v1/games/" + id + "/join"
	h.refused(http.StatusBadRequest, "invalid_params", "lease", "POST", join, `{"lease":"yes"}`)
	h.refused(http.StatusBadRequest, "invalid_params", "lease", "POST", join, `{"lease":null}`)
	h.refused(http.StatusBadRequest, "invalid_request", "", "POST", join, `{"lease":true,"player":"me"}`)
	h.refused(http.StatusBadRequest, "invalid_request", "", "POST", join, `lease`)
	h.refused(http.StatusUnsupportedMediaType, "invalid_request", "", "POST", join, `{"lease":true}`, "Content-Type", "text/plain")
	if g := h.listed(id); g["status"] != "stopped" || g["leased"] != false {
		t.Fatalf("after the refused joins: %v", g)
	}
}
