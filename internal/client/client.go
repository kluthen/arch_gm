// Package client is the Go client of archgm's HTTP API: one method per
// route, sending that route's request and decoding its document. A
// refusal comes back as the API's error document, a *session.Error; a
// transport failure (no connection, a response that is not the API's) as
// a *TransportError. The client holds no game state and writes no file.
package client

// @spec-link [[req_player_cli]]
// @spec-link [[req_engine_api]]

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/httpapi"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// DefaultServer is the server a client asks when it is given none.
const DefaultServer = "http://127.0.0.1:8765"

// RequestTimeout bounds every request but the wait and the stream.
const RequestTimeout = 60 * time.Second

// WaitMargin is what a wait's HTTP timeout adds to the wait's own.
const WaitMargin = 30 * time.Second

// defaultWait is the server's wait timeout when none is given (MS §14.4).
const defaultWait = 60 * time.Second

// maxResponse bounds a response body the client reads: a document of the
// API, a save included, stays well under it.
const maxResponse = 64 << 20

// Client talks to one server.
type Client struct {
	base string // scheme://host:port
	hc   *http.Client
}

// TransportError is a failure that is no refusal: the server could not be
// reached, or answered with something that is not the API's.
type TransportError struct {
	Op  string // the route, "GET /v1/games"
	Err error
}

func (e *TransportError) Error() string { return e.Op + ": " + e.Err.Error() }
func (e *TransportError) Unwrap() error { return e.Err }

// ParseServer checks a server's base URL: scheme http, a host and a port,
// no path, query or fragment. It returns the URL as the client uses it.
// @spec-link [[api_player_client]]
func ParseServer(text string) (string, error) {
	u, err := url.Parse(text)
	if err != nil {
		return "", fmt.Errorf("the server %q is not a URL: %v", text, err)
	}
	if u.Scheme != "http" || u.Host == "" || u.Port() == "" || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return "", fmt.Errorf("the server %q is not an http://host:port base URL", text)
	}
	return "http://" + u.Host, nil
}

// New is a client of the server at base, a URL ParseServer accepts.
func New(base string) (*Client, error) {
	b, err := ParseServer(base)
	if err != nil {
		return nil, err
	}
	return &Client{base: b, hc: &http.Client{}}, nil
}

// Base is the server's base URL.
func (c *Client) Base() string { return c.base }

// do sends a request and decodes the response's document into out (nil
// discards it). timeout 0 means no timeout beyond ctx's.
func (c *Client) do(ctx context.Context, timeout time.Duration, method, path string, query url.Values, body, out any) error {
	op := method + " " + path
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	resp, err := c.send(ctx, method, path, query, body)
	if err != nil {
		return &TransportError{Op: op, Err: err}
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return &TransportError{Op: op, Err: err}
	}
	if len(data) > maxResponse {
		return &TransportError{Op: op, Err: errors.New("the response is over its size limit")}
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return refusal(op, resp.StatusCode, data)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return &TransportError{Op: op, Err: fmt.Errorf("the response is not the API's document: %v", err)}
	}
	return nil
}

// send sends a request; body, when not nil, as application/json.
func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any) (*http.Response, error) {
	var r io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(data)
	}
	target := c.base + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, r)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	return c.hc.Do(req)
}

// errorDocument is the API's error document.
type errorDocument struct {
	API     *int            `json:"api"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Path    string          `json:"path"`
	Result  *session.Result `json:"result"`
}

// refusal is a non-2xx response: the API's error document as a
// *session.Error, or a transport error when the body is not one.
// @spec-link [[api_player_client]]
func refusal(op string, status int, data []byte) error {
	var d errorDocument
	if err := json.Unmarshal(data, &d); err != nil || d.API == nil || d.Code == "" {
		return &TransportError{Op: op, Err: fmt.Errorf("HTTP %d, not the API's error document", status)}
	}
	return &session.Error{Code: d.Code, Message: d.Message, Path: d.Path, Result: d.Result}
}

// gamePath is a game's route path, rest appended.
func gamePath(id string, rest ...string) string {
	p := "/v1/games/" + url.PathEscape(id)
	for _, r := range rest {
		p += "/" + url.PathEscape(r)
	}
	return p
}

func viewQuery(v view.View) url.Values {
	if v == view.Omniscient {
		return url.Values{"view": {"omniscient"}}
	}
	return nil
}

// Create is POST /v1/games: a game of the scenario named by its id. An
// empty id names no scenario, the body {}, for a playtest server, which
// has only one (MS §14.5).
func (c *Client) Create(ctx context.Context, scenario string) (httpapi.GameRef, error) {
	body := map[string]string{}
	if scenario != "" {
		body["scenario"] = scenario
	}
	var d httpapi.GameRef
	err := c.do(ctx, RequestTimeout, http.MethodPost, "/v1/games", nil, body, &d)
	return d, err
}

// List is GET /v1/games.
func (c *Client) List(ctx context.Context) (httpapi.Listing, error) {
	var d httpapi.Listing
	err := c.do(ctx, RequestTimeout, http.MethodGet, "/v1/games", nil, nil, &d)
	return d, err
}

// State is GET /v1/games/{id}, in view v.
func (c *Client) State(ctx context.Context, id string, v view.View) (view.Document, error) {
	var d view.Document
	err := c.do(ctx, RequestTimeout, http.MethodGet, gamePath(id), viewQuery(v), nil, &d)
	return d, err
}

// Delete is DELETE /v1/games/{id}.
func (c *Client) Delete(ctx context.Context, id string) (httpapi.GameRef, error) {
	var d httpapi.GameRef
	err := c.do(ctx, RequestTimeout, http.MethodDelete, gamePath(id), nil, nil, &d)
	return d, err
}

// Join is POST join.
func (c *Client) Join(ctx context.Context, id string) (httpapi.GameStatus, error) {
	var d httpapi.GameStatus
	err := c.do(ctx, RequestTimeout, http.MethodPost, gamePath(id, "join"), nil, nil, &d)
	return d, err
}

// Leave is POST leave.
func (c *Client) Leave(ctx context.Context, id string) (httpapi.GameStatus, error) {
	var d httpapi.GameStatus
	err := c.do(ctx, RequestTimeout, http.MethodPost, gamePath(id, "leave"), nil, nil, &d)
	return d, err
}

// Speed is PUT speed: speed a speed of the ladder ("1" … "10000") or
// "max", until, for max only, an instant or "month-end" ("" for none).
// A speed of the ladder is sent as the number it is, max as a string;
// anything else is sent as a string, for the server to refuse.
func (c *Client) Speed(ctx context.Context, id, speed, until string) (httpapi.GameStatus, error) {
	body := map[string]any{"speed": speed}
	if n, err := strconv.ParseUint(speed, 10, 32); err == nil && !strings.HasPrefix(speed, "0") {
		body["speed"] = n
	}
	if until != "" {
		body["until"] = until
	}
	var d httpapi.GameStatus
	err := c.do(ctx, RequestTimeout, http.MethodPut, gamePath(id, "speed"), nil, body, &d)
	return d, err
}

// Wait is GET wait: timeout 0 for the server's default, since nil for the
// tick the server keeps. Its HTTP timeout is the wait's plus WaitMargin.
// @spec-link [[api_player_client]]
func (c *Client) Wait(ctx context.Context, id string, timeout time.Duration, since *int64) (httpapi.WaitDocument, error) {
	q := url.Values{}
	effective := defaultWait
	if timeout > 0 {
		q.Set("timeout", strconv.FormatInt(int64(timeout/time.Second), 10)+"s")
		effective = timeout
	}
	if since != nil {
		q.Set("since", strconv.FormatInt(*since, 10))
	}
	var d httpapi.WaitDocument
	err := c.do(ctx, effective+WaitMargin, http.MethodGet, gamePath(id, "wait"), q, nil, &d)
	return d, err
}

// Actions is GET actions: the actions available now.
func (c *Client) Actions(ctx context.Context, id string) (avail.Listing, error) {
	var d avail.Listing
	err := c.do(ctx, RequestTimeout, http.MethodGet, gamePath(id, "actions"), nil, nil, &d)
	return d, err
}

// Act is POST actions: an action submitted for the tick the game is at.
func (c *Client) Act(ctx context.Context, id, kind, target string, params map[string]json.RawMessage) (httpapi.Accepted, error) {
	if params == nil {
		params = map[string]json.RawMessage{}
	}
	body := struct {
		Kind   string                     `json:"kind"`
		Target string                     `json:"target"`
		Params map[string]json.RawMessage `json:"params"`
	}{kind, target, params}
	var d httpapi.Accepted
	err := c.do(ctx, RequestTimeout, http.MethodPost, gamePath(id, "actions"), nil, body, &d)
	return d, err
}

// PolicyEstimate is POST policies/estimate: the estimate of an unsaved
// policy from set_policy's parameters; target names the policy it would
// replace, "" for a new one. No time moves and nothing is saved.
func (c *Client) PolicyEstimate(ctx context.Context, id, target string, params map[string]json.RawMessage) (view.Estimate, error) {
	if params == nil {
		params = map[string]json.RawMessage{}
	}
	body := struct {
		Target string                     `json:"target,omitempty"`
		Params map[string]json.RawMessage `json:"params"`
	}{target, params}
	var d view.Estimate
	err := c.do(ctx, RequestTimeout, http.MethodPost, gamePath(id, "policies", "estimate"), nil, body, &d)
	return d, err
}

// Alerts is GET alerts: the rules, each with its alert's state.
func (c *Client) Alerts(ctx context.Context, id string) (httpapi.AlertsDocument, error) {
	var d httpapi.AlertsDocument
	err := c.do(ctx, RequestTimeout, http.MethodGet, gamePath(id, "alerts"), nil, nil, &d)
	return d, err
}

// AlertSet is POST alerts.
func (c *Client) AlertSet(ctx context.Context, id, rule, condition string) (httpapi.Accepted, error) {
	var d httpapi.Accepted
	err := c.do(ctx, RequestTimeout, http.MethodPost, gamePath(id, "alerts"), nil,
		map[string]string{"rule": rule, "condition": condition}, &d)
	return d, err
}

// AlertDelete is DELETE alerts/{rule}.
func (c *Client) AlertDelete(ctx context.Context, id, rule string) (httpapi.Accepted, error) {
	var d httpapi.Accepted
	err := c.do(ctx, RequestTimeout, http.MethodDelete, gamePath(id, "alerts", rule), nil, nil, &d)
	return d, err
}

// AlertAck is POST alerts/{rule}/ack.
func (c *Client) AlertAck(ctx context.Context, id, rule string) (httpapi.Accepted, error) {
	var d httpapi.Accepted
	err := c.do(ctx, RequestTimeout, http.MethodPost, gamePath(id, "alerts", rule, "ack"), nil, nil, &d)
	return d, err
}

// History is GET history/{observable}: from and to RFC 3339 instants, ""
// for the server's defaults.
func (c *Client) History(ctx context.Context, id, observable, from, to string) (httpapi.History, error) {
	q := url.Values{}
	if from != "" {
		q.Set("from", from)
	}
	if to != "" {
		q.Set("to", to)
	}
	var d httpapi.History
	err := c.do(ctx, RequestTimeout, http.MethodGet, gamePath(id, "history", observable), q, nil, &d)
	return d, err
}

func sinceQuery(since int64) url.Values {
	return url.Values{"since": {strconv.FormatInt(since, 10)}}
}

// Notices is GET notices from tick since.
func (c *Client) Notices(ctx context.Context, id string, since int64) (httpapi.NoticesDocument, error) {
	var d httpapi.NoticesDocument
	err := c.do(ctx, RequestTimeout, http.MethodGet, gamePath(id, "notices"), sinceQuery(since), nil, &d)
	return d, err
}

// Ledger is GET ledger from tick since.
func (c *Client) Ledger(ctx context.Context, id string, since int64) (httpapi.LedgerDocument, error) {
	var d httpapi.LedgerDocument
	err := c.do(ctx, RequestTimeout, http.MethodGet, gamePath(id, "ledger"), sinceQuery(since), nil, &d)
	return d, err
}

// AlertLog is GET alert-log from tick since.
func (c *Client) AlertLog(ctx context.Context, id string, since int64) (httpapi.AlertLogDocument, error) {
	var d httpapi.AlertLogDocument
	err := c.do(ctx, RequestTimeout, http.MethodGet, gamePath(id, "alert-log"), sinceQuery(since), nil, &d)
	return d, err
}

// Result is GET result in view v: nil while the game runs.
func (c *Client) Result(ctx context.Context, id string, v view.View) (*session.Result, error) {
	var d *session.Result
	err := c.do(ctx, RequestTimeout, http.MethodGet, gamePath(id, "result"), viewQuery(v), nil, &d)
	return d, err
}

// Save is GET save, the save document as the server sends it (an author
// server only).
func (c *Client) Save(ctx context.Context, id string) (json.RawMessage, error) {
	var d json.RawMessage
	err := c.do(ctx, RequestTimeout, http.MethodGet, gamePath(id, "save"), nil, nil, &d)
	return d, err
}

// Stream is GET stream: the game's server-sent events in view v, frames
// at cadence of game time (0 for the server's real-time frames). The
// caller reads the body and closes it; cancelling ctx ends the stream.
func (c *Client) Stream(ctx context.Context, id string, v view.View, cadence time.Duration) (io.ReadCloser, error) {
	op := http.MethodGet + " " + gamePath(id, "stream")
	q := viewQuery(v)
	if cadence > 0 {
		if q == nil {
			q = url.Values{}
		}
		q.Set("cadence", strconv.FormatInt(int64(cadence/time.Second), 10)+"s")
	}
	resp, err := c.send(ctx, http.MethodGet, gamePath(id, "stream"), q, nil)
	if err != nil {
		return nil, &TransportError{Op: op, Err: err}
	}
	if resp.StatusCode != http.StatusOK {
		defer func() { _ = resp.Body.Close() }()
		data, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
		return nil, refusal(op, resp.StatusCode, data)
	}
	return resp.Body, nil
}
