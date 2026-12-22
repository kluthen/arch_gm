package httpapi

import (
	"mime"
	"net"
	"net/http"
	"strings"
)

// hostCheck holds what the Host and Origin headers may name: the public
// address, or localhost with its port, for Host; the http origins of the
// same two for Origin (localhost's only when the public address has a
// port).
type hostCheck struct {
	hosts   map[string]bool
	origins map[string]bool
}

// @spec-link [[rule_host_and_origin_checked]]
func newHostCheck(public string) hostCheck {
	public = strings.ToLower(public)
	c := hostCheck{hosts: map[string]bool{public: true}, origins: map[string]bool{"http://" + public: true}}
	if _, port, err := net.SplitHostPort(public); err == nil {
		c.hosts["localhost:"+port] = true
		c.origins["http://localhost:"+port] = true
	}
	return c
}

// check refuses a request whose Host names anything but the public
// address or localhost with its port, or whose Origin, when present, is
// not exactly one of the accepted origins (forbidden_origin): it stops
// another web page from driving the server or reading its games through a
// rebound name.
// @spec-link [[rule_host_and_origin_checked]]
func (c hostCheck) check(r *http.Request) error {
	if !c.hosts[strings.ToLower(r.Host)] {
		return refuse(codeForbiddenOrig, "", "the Host %q is not the server's address", r.Host)
	}
	if origins, present := r.Header["Origin"]; present {
		if len(origins) != 1 || !c.origins[strings.ToLower(origins[0])] {
			return refuse(codeForbiddenOrig, "", "the Origin %q is not the server's", strings.Join(origins, ", "))
		}
	}
	return nil
}

// The routes, by their patterns.
const (
	routeCreate      = "POST /v1/games"
	routeList        = "GET /v1/games"
	routeState       = "GET /v1/games/{id}"
	routeDelete      = "DELETE /v1/games/{id}"
	routeJoin        = "POST /v1/games/{id}/join"
	routeLeave       = "POST /v1/games/{id}/leave"
	routeSpeed       = "PUT /v1/games/{id}/speed"
	routeWait        = "GET /v1/games/{id}/wait"
	routeActions     = "GET /v1/games/{id}/actions"
	routeAct         = "POST /v1/games/{id}/actions"
	routeEstimate    = "POST /v1/games/{id}/policies/estimate"
	routeAlerts      = "GET /v1/games/{id}/alerts"
	routeAlertSet    = "POST /v1/games/{id}/alerts"
	routeAlertDelete = "DELETE /v1/games/{id}/alerts/{rule}"
	routeAlertAck    = "POST /v1/games/{id}/alerts/{rule}/ack"
	routeHistory     = "GET /v1/games/{id}/history/{observable}"
	routeNotices     = "GET /v1/games/{id}/notices"
	routeLedger      = "GET /v1/games/{id}/ledger"
	routeAlertLog    = "GET /v1/games/{id}/alert-log"
	routeResult      = "GET /v1/games/{id}/result"
	routeSave        = "GET /v1/games/{id}/save"
	routeStream      = "GET /v1/games/{id}/stream"
	routeScenarios   = "GET /v1/scenarios"
)

// withBody are the routes that take a JSON body.
var withBody = map[string]bool{routeCreate: true, routeSpeed: true, routeAct: true, routeAlertSet: true, routeEstimate: true}

// withOptionalBody are the routes that may take a JSON body, or none: the
// join, whose body asks for a lease.
var withOptionalBody = map[string]bool{routeJoin: true}

// withView are the routes that take ?view=.
var withView = map[string]bool{routeState: true, routeResult: true, routeStream: true}

// guard runs the guards a request passes once its route is known, in
// order: the body's media type on a route with a body, or one that may
// take a body and was sent one (415); the mode: an
// author operation (the omniscient view, the save) on a server without
// --author or a playtest server, and a deletion on a playtest server. A
// game from a scenario document or a save, which only its body names, is
// checked by its handler. A refused request changes nothing.
// @spec-link [[api_http_server]]
// @spec-link [[rule_omniscient_view_author_only]]
// @spec-link [[rule_saves_author_only]]
// @spec-link [[rule_playtest_mode_server]]
// @spec-link [[rule_denials_visible_but_blocked]]
func (s *Server) guard(r *http.Request, route string) error {
	if withBody[route] || withOptionalBody[route] && r.ContentLength != 0 {
		mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mt != "application/json" {
			return &routeError{status: http.StatusUnsupportedMediaType,
				err: refuseErr(codeInvalidRequest, "", "the body must be application/json")}
		}
	}
	if withView[route] && r.URL.Query().Get("view") == "omniscient" && !s.authorMode() {
		return refuseErr(codeViewForbidden, "view", "the omniscient view "+s.whyNotAuthor())
	}
	switch route {
	case routeSave:
		return s.authorOnly("downloading a save")
	case routeDelete:
		if s.cfg.Playtest != "" {
			return refuseErr(codePlaytestLimit, "", "a playtest server deletes no game")
		}
	}
	return nil
}

// authorMode reports whether the server serves author operations.
// @spec-link [[rule_author_mode_server]]
// @spec-link [[rule_playtest_mode_server]]
func (s *Server) authorMode() bool { return s.cfg.Author && s.cfg.Playtest == "" }

// whyNotAuthor says why the server refuses an author operation.
func (s *Server) whyNotAuthor() string {
	if s.cfg.Playtest != "" {
		return "is never served by a playtest server"
	}
	return "needs a server started with --author"
}

// authorOnly refuses author operation what unless the server serves them.
// @spec-link [[rule_saves_author_only]]
func (s *Server) authorOnly(what string) error {
	if s.authorMode() {
		return nil
	}
	return refuseErr(codeAuthorOnly, "", what+" "+s.whyNotAuthor())
}
