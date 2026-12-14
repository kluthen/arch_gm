package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// A server's base URL is http://host:port, nothing else.
//
// @test-link [[api_player_client]]
func TestParseServer(t *testing.T) {
	for text, want := range map[string]string{
		"http://127.0.0.1:8765":  "http://127.0.0.1:8765",
		"http://127.0.0.1:8765/": "http://127.0.0.1:8765",
		"http://localhost:1":     "http://localhost:1",
	} {
		if got, err := ParseServer(text); err != nil || got != want {
			t.Errorf("%q: %q, %v; want %q", text, got, err, want)
		}
	}
	for _, text := range []string{"", "127.0.0.1:8765", "https://127.0.0.1:8765", "http://127.0.0.1",
		"http://127.0.0.1:8765/v1", "http://127.0.0.1:8765?a=1", "http://u@127.0.0.1:8765", "http://127.0.0.1:8765#x"} {
		if _, err := ParseServer(text); err == nil {
			t.Errorf("%q accepted", text)
		}
	}
}

// recorded is a request the fake server was sent.
type recorded struct {
	method, path, query, body, contentType string
}

// fake is a server that records each request and answers it with status
// and body.
func fake(t *testing.T, status int, body string) (*Client, *[]recorded) {
	t.Helper()
	var got []recorded
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, recorded{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, string(b), r.Header.Get("Content-Type")})
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	c, err := New(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return c, &got
}

// Each method sends its route's request: the ladder's speeds as numbers
// and max as a string, a game with no scenario named as {}, the wait's
// timeout in whole seconds.
//
// @test-link [[api_player_client]]
func TestRequests(t *testing.T) {
	ctx := context.Background()
	c, got := fake(t, http.StatusOK, `{"api": 1}`)
	since := int64(42)
	calls := []struct {
		call func() error
		want recorded
	}{
		{func() error { _, err := c.Create(ctx, "few-days"); return err },
			recorded{"POST", "/v1/games", "", `{"scenario":"few-days"}`, "application/json"}},
		{func() error { _, err := c.Create(ctx, ""); return err },
			recorded{"POST", "/v1/games", "", `{}`, "application/json"}},
		{func() error { _, err := c.Speed(ctx, "g-1", "100", ""); return err },
			recorded{"PUT", "/v1/games/g-1/speed", "", `{"speed":100}`, "application/json"}},
		{func() error { _, err := c.Speed(ctx, "g-1", "max", "month-end"); return err },
			recorded{"PUT", "/v1/games/g-1/speed", "", `{"speed":"max","until":"month-end"}`, "application/json"}},
		{func() error { _, err := c.Wait(ctx, "g-1", 240*time.Second, &since); return err },
			recorded{"GET", "/v1/games/g-1/wait", "since=42&timeout=240s", "", ""}},
		{func() error {
			_, err := c.Act(ctx, "g-1", "resize", "app", map[string]json.RawMessage{"size": json.RawMessage(`"vm-2"`)})
			return err
		}, recorded{"POST", "/v1/games/g-1/actions", "", `{"kind":"resize","target":"app","params":{"size":"vm-2"}}`, "application/json"}},
		{func() error {
			_, err := c.PolicyEstimate(ctx, "g-1", "nightly", map[string]json.RawMessage{"kind": json.RawMessage(`"full"`)})
			return err
		}, recorded{"POST", "/v1/games/g-1/policies/estimate", "", `{"target":"nightly","params":{"kind":"full"}}`, "application/json"}},
		{func() error { _, err := c.PolicyEstimate(ctx, "g-1", "", nil); return err },
			recorded{"POST", "/v1/games/g-1/policies/estimate", "", `{"params":{}}`, "application/json"}},
		{func() error { _, err := c.AlertDelete(ctx, "g-1", "app cpu"); return err },
			recorded{"DELETE", "/v1/games/g-1/alerts/app%20cpu", "", "", ""}},
		{func() error { _, err := c.State(ctx, "g-1", view.Omniscient); return err },
			recorded{"GET", "/v1/games/g-1", "view=omniscient", "", ""}},
		{func() error { _, err := c.Notices(ctx, "g-1", 7); return err },
			recorded{"GET", "/v1/games/g-1/notices", "since=7", "", ""}},
	}
	for i, k := range calls {
		if err := k.call(); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		if r := (*got)[len(*got)-1]; r != k.want {
			t.Errorf("call %d sent %+v, want %+v", i, r, k.want)
		}
	}
}

// A refusal is the API's error document as a *session.Error; anything
// else is a transport failure.
//
// @test-link [[api_player_client]]
// @test-link [[rule_denials_visible_but_blocked]]
func TestRefusalsAndTransportFailures(t *testing.T) {
	ctx := context.Background()
	c, _ := fake(t, http.StatusBadRequest, `{"api": 1, "code": "invalid_params", "message": "no", "path": "until"}`)
	_, err := c.Speed(ctx, "g-1", "max", "2020-01-01T00:00:00Z")
	var se *session.Error
	if !errors.As(err, &se) || se.Code != "invalid_params" || se.Path != "until" || se.Message != "no" {
		t.Fatalf("a refusal: %v", err)
	}

	c, _ = fake(t, http.StatusBadGateway, `<html>bad gateway</html>`)
	_, err = c.List(ctx)
	var te *TransportError
	if !errors.As(err, &te) || errors.As(err, &se) {
		t.Fatalf("a response that is not the API's: %v", err)
	}
	c, _ = fake(t, http.StatusOK, `not json`)
	if _, err = c.List(ctx); !errors.As(err, &te) {
		t.Fatalf("a body that is not a document: %v", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	c, err = New("http://" + addr)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.List(ctx); !errors.As(err, &te) || !strings.Contains(err.Error(), addr) {
		t.Fatalf("no server: %v", err)
	}
}
