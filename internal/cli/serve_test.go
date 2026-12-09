package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/save"
)

// syncBuffer is a buffer the server writes to while the test reads it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// scenariosRoot is a scenarios root holding few-days.
func scenariosRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	text, err := os.ReadFile(fewDaysYAML)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "few-days"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "few-days", "scenario.yaml"), text, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// freePort is a port nothing listens on, on loopback.
func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	return port
}

// call sends a request to addr with Host host.
func call(t *testing.T, method, addr, host, path, body string) (int, map[string]any) {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, "http://"+addr+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = host
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var d map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, d
}

// archgm serve bound to 0.0.0.0 with --public-addr 127.0.0.1:<port> warns,
// serves a request whose Host names the public address and refuses one
// naming the bound address; an interrupt leaves every running game with
// its save written and shutdown in its live log, and the server exits 0.
//
// @test-link [[api_http_server]]
// @test-link [[rule_server_loopback_by_default]]
// @test-link [[rule_host_and_origin_checked]]
// @test-link [[rule_server_writes_saves]]
func TestServeBehindAPublishedPortAndInterrupted(t *testing.T) {
	port := freePort(t)
	public := "127.0.0.1:" + port
	o := serveOptions{addr: "0.0.0.0:" + port, public: public, data: t.TempDir(), scenarios: scenariosRoot(t)}
	var stdout, stderr syncBuffer
	ctx, interrupt := context.WithCancel(context.Background())
	defer interrupt()
	ready := make(chan string, 1)
	exited := make(chan int, 1)
	go func() { exited <- serve(ctx, o, &env{stdout: &stdout, stderr: &stderr}, func(a string) { ready <- a }) }()
	var bound string
	select {
	case bound = <-ready:
	case status := <-exited:
		t.Fatalf("serve exited %d: %s", status, stderr.String())
	}
	if !strings.Contains(stderr.String(), "warning: listening on "+bound) {
		t.Fatalf("no warning for a non-loopback address: %q", stderr.String())
	}

	status, d := call(t, "POST", public, public, "/v1/games", `{"scenario": "few-days"}`)
	if status != http.StatusCreated {
		t.Fatalf("create through the public address: %d %v", status, d)
	}
	id := d["id"].(string)
	if status, d := call(t, "GET", public, bound, "/v1/games", ""); status != http.StatusForbidden || d["code"] != "forbidden_origin" {
		t.Fatalf("Host naming the bound address: %d %v", status, d)
	}
	if status, d := call(t, "POST", public, public, "/v1/games/"+id+"/join", ""); status != http.StatusOK {
		t.Fatalf("join: %d %v", status, d)
	}

	interrupt()
	if status := <-exited; status != exitOK {
		t.Fatalf("serve exited %d: %s", status, stderr.String())
	}
	if _, err := save.ReadFile(live.SavePath(o.data, id)); err != nil {
		t.Fatal(err)
	}
	logged, err := os.ReadFile(live.LogPath(o.data, id))
	if err != nil || !strings.Contains(string(logged), `"reason":"shutdown"`) {
		t.Fatalf("the live log: %s %v", logged, err)
	}
}

// serve's flags: --author with --playtest, --playtest without --max-games
// or naming no scenario, and --max-games alone are usage errors, exit
// status 2, before anything is bound; ARCHGM_PUBLIC_ADDR is the public
// address when --public-addr does not name one.
//
// @test-link [[api_http_server]]
// @test-link [[rule_playtest_mode_server]]
func TestServeFlags(t *testing.T) {
	root := scenariosRoot(t)
	for _, args := range [][]string{
		{"--author", "--playtest", "few-days", "--max-games", "2", "--scenarios", root},
		{"--playtest", "few-days", "--scenarios", root},
		{"--playtest", "few-days", "--max-games", "0", "--scenarios", root},
		{"--playtest", "../few-days", "--max-games", "1", "--scenarios", root},
		{"--playtest", "nothing", "--max-games", "1", "--scenarios", root},
		{"--max-games", "1"},
		{"extra"},
	} {
		status, stdout, stderr := run(append([]string{"serve"}, args...)...)
		if status != exitUsage || stdout != "" {
			t.Errorf("serve %v: status %d, stdout %q, stderr %q", args, status, stdout, stderr)
		}
	}
	t.Setenv(PublicAddrEnv, "127.0.0.1:9999")
	var stderr bytes.Buffer
	o, _, ok := serveFlags(serveCommand, []string{"--playtest", "few-days", "--max-games", "1", "--scenarios", root}, &env{stdout: io.Discard, stderr: &stderr})
	if !ok || o.public != "127.0.0.1:9999" || o.addr != "127.0.0.1:8765" || o.data != ".archgm" {
		t.Fatalf("the options: %+v %s", o, stderr.String())
	}
}

// archgm serve prints the address to open the UI at, its public address,
// before the API's line; a playtest server serves no UI and prints none.
//
// @test-link [[req_browser_ui]]
// @test-link [[rule_no_ui_on_playtest_server]]
func TestServePrintsTheUIAddress(t *testing.T) {
	for _, playtest := range []string{"", "few-days"} {
		port := freePort(t)
		public := "127.0.0.1:" + port
		o := serveOptions{addr: public, public: public, data: t.TempDir(), scenarios: scenariosRoot(t), playtest: playtest, maxGames: 1}
		var stdout, stderr syncBuffer
		ctx, interrupt := context.WithCancel(context.Background())
		ready := make(chan string, 1)
		exited := make(chan int, 1)
		go func() { exited <- serve(ctx, o, &env{stdout: &stdout, stderr: &stderr}, func(a string) { ready <- a }) }()
		select {
		case <-ready:
		case status := <-exited:
			interrupt()
			t.Fatalf("serve exited %d: %s", status, stderr.String())
		}
		interrupt()
		if status := <-exited; status != exitOK {
			t.Fatalf("serve exited %d: %s", status, stderr.String())
		}
		lines := strings.Split(stdout.String(), "\n")
		api := "archgm serve: serving http://" + public + "/v1 (listening on " + public + ")"
		if playtest != "" {
			if lines[0] != api || strings.Contains(stdout.String(), "open http://") {
				t.Errorf("a playtest server printed %q", stdout.String())
			}
			continue
		}
		if len(lines) < 2 || lines[0] != uiLine(public) || lines[1] != api {
			t.Errorf("serve printed %q", stdout.String())
		}
		if !strings.HasPrefix(uiLine(public), "archgm serve: open http://"+public+"/ in a browser to play") {
			t.Errorf("the UI's line is %q", uiLine(public))
		}
	}
}
