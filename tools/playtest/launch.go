package main

// @spec-link [[req_playtest_launcher]]
// @spec-link [[rule_playtest_mode_server]]
// @spec-link [[req_playtest]]

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The files and folders the launch reads and writes.
const (
	briefingFile   = "briefing.md"
	reportFile     = "report.md"
	sandboxPath    = "sandbox.path"
	referenceFile  = "reference.md"
	summaryFile    = "summary.json"
	solutionFile   = "solution.save.json"
	playtestRoot   = ".playtest"
	agentName      = "playtester"
	agentFile      = ".claude/agents/playtester.md"
	settingsFile   = ".claude/playtester.settings.json"
	skillsDir      = ".claude/skills"
	sessionProgram = "claude"
)

// The playtester's skills, handed to the session as a plugin.
var skills = []string{"playtest", "player-cli"}

// openingPrompt is the session's fixed opening prompt.
const openingPrompt = "Play the scenario that briefing.md, in your working directory, describes: " +
	"follow your playtest skill, try to win, and write your report to report.md."

// The launch's waits.
const (
	serverStartWait = 10 * time.Second // GET /v1/games answering
	sessionGrace    = 10 * time.Second // from the interrupt at the limit to the kill
	serverStopWait  = time.Minute      // from the interrupt to the kill
)

// launchOptions are a playtest's launch.
type launchOptions struct {
	ID        string
	Games     int
	TimeLimit time.Duration
	// Root is the repository root: .playtest/ and .claude/ are read and
	// made there.
	Root string
	// Scenarios is the scenarios root: the scenario is read from
	// <Scenarios>/<id>/, and its playtest/ written there.
	Scenarios string
	// Hardware is the hardware catalogue directory the scenario's models
	// are read from, by the launcher and by the server.
	Hardware string
	// Archgm is the archgm binary; its folder goes first on the session's
	// PATH.
	Archgm         string
	Stdout, Stderr io.Writer

	// program, when set, replaces the session's program: the test seam,
	// set by the tests only.
	program string
	// grace, when set, replaces sessionGrace: the tests only.
	grace time.Duration
}

// layout is a playtest's working directory, .playtest/<id>-<k>/, and its
// sandbox, made outside the repository.
type layout struct {
	dir, sandbox, server, session string
}

// launch runs the playtest: the layout made, the server started, the
// session run until it ends or the time limit ends it, the server stopped
// by its normal shutdown, then the playtest's files written from the saves
// and live logs.
func launch(ctx context.Context, o launchOptions) error {
	for _, p := range append([]string{agentFile, settingsFile}, skillPaths()...) {
		if _, err := os.Stat(filepath.Join(o.Root, p)); err != nil {
			return fmt.Errorf("the playtester's %s: %w", p, err)
		}
	}
	l, err := makeLayout(o)
	if err != nil {
		return err
	}
	fmt.Fprintf(o.Stdout, "playtest: %s, %d games, time limit %s, in %s, sandbox %s\n", o.ID, o.Games, formatDuration(o.TimeLimit), l.dir, l.sandbox)
	if err := prepareSession(o, l); err != nil {
		return err
	}
	server, url, err := startServer(o, l)
	if err != nil {
		return err
	}
	cut, err := runSession(ctx, o, l, url)
	if serr := stopServer(server); err == nil {
		err = serr
	}
	if err != nil {
		return err
	}
	return writePlaytest(o, l, cut)
}

// skillPaths are the playtester's skills' folders under the root.
func skillPaths() []string {
	var out []string
	for _, s := range skills {
		out = append(out, filepath.Join(skillsDir, s))
	}
	return out
}

// makeLayout makes .playtest/<id>-<k>/, k one more than the highest k
// already there for the id, holding server/, session/ and sandbox.path; and
// the sandbox, holding only briefing.md, a fresh directory under the
// system's temporary directory, outside the repository, so that no
// CLAUDE.md, skill, agent or project memory of the repository reaches the
// session (spec D153). sandbox.path holds the sandbox's path.
// @spec-link [[specification_playtest_launch]]
// @spec-link [[rule_playtester_plays_blind]]
func makeLayout(o launchOptions) (layout, error) {
	text, err := briefing(o.Scenarios, o.Hardware, o.ID)
	if err != nil {
		return layout{}, err
	}
	root := filepath.Join(o.Root, playtestRoot)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return layout{}, err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return layout{}, err
	}
	k := 1
	for _, e := range entries {
		rest, ok := strings.CutPrefix(e.Name(), o.ID+"-")
		if n, err := strconv.Atoi(rest); ok && err == nil && n >= k {
			k = n + 1
		}
	}
	dir := filepath.Join(root, fmt.Sprintf("%s-%d", o.ID, k))
	l := layout{dir: dir, server: filepath.Join(dir, "server"), session: filepath.Join(dir, "session")}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return layout{}, err
	}
	for _, d := range []string{l.server, l.session} {
		if err := os.Mkdir(d, 0o755); err != nil {
			return layout{}, err
		}
	}
	if l.sandbox, err = os.MkdirTemp("", fmt.Sprintf("archgm-playtest-%s-%d-", o.ID, k)); err != nil {
		return layout{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, sandboxPath), []byte(l.sandbox+"\n"), 0o644); err != nil {
		return layout{}, err
	}
	return l, os.WriteFile(filepath.Join(l.sandbox, briefingFile), []byte(text), 0o644)
}

// briefing is sandbox/briefing.md's text, from scenarios/<id>/scenario.yaml
// read with the hardware catalogue in dir: its title as a heading, then its
// briefing.
func briefing(scenarios, dir, id string) (string, error) {
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		return "", err
	}
	// A faulty model file is left out, as the server leaves it out: a
	// scenario using it is refused on loading.
	cat, _, err := scenario.ReadCatalogue(set, dir)
	if err != nil {
		return "", fmt.Errorf("the hardware catalogue: %w", err)
	}
	path := filepath.Join(scenarios, id, "scenario.yaml")
	sc, err := scenario.LoadFile(set, cat, path)
	var pathErr *fs.PathError
	if err != nil && !errors.As(err, &pathErr) {
		err = fmt.Errorf("%s: %w", path, err)
	}
	if err != nil {
		return "", err
	}
	return "# " + sc.Title + "\n\n" + sc.Briefing, nil
}

// prepareSession assembles in session/ what the session is handed: the
// playtester definition as a session agent (agents.json) and its skills as
// a plugin (plugin/). Nothing of it goes into the sandbox. The session may
// read no file outside the sandbox, so the player-cli copy's SKILL.md ends
// with its reference.md appended, which reaches the session when the skill
// loads (spec D154); the repository's files stay as they are.
func prepareSession(o launchOptions, l layout) error {
	def, err := os.ReadFile(filepath.Join(o.Root, agentFile))
	if err != nil {
		return err
	}
	agent, err := sessionAgent(def)
	if err != nil {
		return fmt.Errorf("%s: %w", agentFile, err)
	}
	data, err := json.MarshalIndent(map[string]any{agentName: agent}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(l.session, "agents.json"), append(data, '\n'), 0o644); err != nil {
		return err
	}
	plugin := filepath.Join(l.session, "plugin")
	manifest := []byte(`{"name": "` + agentName + `", "description": "The playtester's skills, for one playtest session."}` + "\n")
	if err := os.MkdirAll(filepath.Join(plugin, ".claude-plugin"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(plugin, ".claude-plugin", "plugin.json"), manifest, 0o644); err != nil {
		return err
	}
	for _, s := range skills {
		if err := os.CopyFS(filepath.Join(plugin, "skills", s), os.DirFS(filepath.Join(o.Root, skillsDir, s))); err != nil {
			return err
		}
	}
	return appendReference(filepath.Join(plugin, "skills", "player-cli"))
}

// appendReference appends a skill folder's reference.md to its SKILL.md,
// after a blank line.
func appendReference(dir string) error {
	ref, err := os.ReadFile(filepath.Join(dir, referenceFile))
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "SKILL.md"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	if _, err := f.Write(append([]byte("\n"), ref...)); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// sessionAgent is an agent file (front matter between --- lines, then the
// prompt) as --agents takes it: its description, tools and model when it
// names them, and its prompt.
func sessionAgent(def []byte) (map[string]any, error) {
	text := strings.ReplaceAll(string(def), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	front, body, closed := strings.Cut(rest, "\n---\n")
	if !ok || !closed {
		return nil, errors.New("no front matter between --- lines")
	}
	agent := map[string]any{"prompt": strings.TrimSpace(body)}
	sc := bufio.NewScanner(strings.NewReader(front))
	for sc.Scan() {
		key, value, ok := strings.Cut(sc.Text(), ":")
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if !ok || value == "" {
			continue
		}
		switch key = strings.TrimSpace(key); key {
		case "description", "model":
			agent[key] = value
		case "tools":
			var tools []string
			for _, t := range strings.Split(value, ",") {
				if t = strings.TrimSpace(t); t != "" {
					tools = append(tools, t)
				}
			}
			agent[key] = tools
		}
	}
	if agent["description"] == nil {
		return nil, errors.New("no description in its front matter")
	}
	return agent, nil
}

// process is a child started in a process group of its own, so that a
// signal reaches what it started too; done is closed once it has exited.
type process struct {
	cmd  *exec.Cmd
	done chan struct{}
	err  error // its Wait's, read once done
}

// start starts cmd in a process group of its own.
func start(cmd *exec.Cmd) (*process, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &process{cmd: cmd, done: make(chan struct{})}
	go func() {
		p.err = cmd.Wait()
		close(p.done)
	}()
	return p, nil
}

// signal sends sig to the process's group.
func (p *process) signal(sig syscall.Signal) { syscall.Kill(-p.cmd.Process.Pid, sig) }

// stop interrupts the process's group, and kills it if it has not exited
// within grace; it reports whether the kill was needed.
func (p *process) stop(grace time.Duration) bool {
	p.signal(syscall.SIGINT)
	select {
	case <-p.done:
		return false
	case <-time.After(grace):
		p.signal(syscall.SIGKILL)
		<-p.done
		return true
	}
}

// startServer starts archgm serve in playtest mode on a free loopback port,
// its output in the playtest's server.log, and waits until GET /v1/games
// answers; it fails if the server does not within serverStartWait.
func startServer(o launchOptions, l layout) (*process, string, error) {
	port, err := freePort()
	if err != nil {
		return nil, "", err
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	logPath := filepath.Join(l.dir, "server.log")
	logFile, err := os.Create(logPath)
	if err != nil {
		return nil, "", err
	}
	defer logFile.Close()
	cmd := exec.Command(o.Archgm, "serve", "--playtest", o.ID, "--max-games", strconv.Itoa(o.Games),
		"--data", l.server, "--scenarios", o.Scenarios, "--hardware", o.Hardware, "--addr", addr)
	cmd.Dir = o.Root
	cmd.Stdout, cmd.Stderr = logFile, logFile
	p, err := start(cmd)
	if err != nil {
		return nil, "", fmt.Errorf("starting the server: %w", err)
	}
	url := "http://" + addr
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(serverStartWait)
	for {
		select {
		case <-p.done:
			return nil, "", fmt.Errorf("the server exited at start: %v (see %s)", p.err, logPath)
		default:
		}
		if resp, err := client.Get(url + "/v1/games"); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return p, url, nil
			}
		}
		if time.Now().After(deadline) {
			p.stop(0)
			return nil, "", fmt.Errorf("the server did not answer within %s (see %s)", serverStartWait, logPath)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// freePort is a loopback port free now.
func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

// stopServer stops the server by its normal shutdown, an interrupt: every
// running game left and saved, shutdown in its live log.
func stopServer(p *process) error {
	if p.stop(serverStopWait) {
		return fmt.Errorf("the server did not shut down within %s: killed", serverStopWait)
	}
	if p.err != nil {
		return fmt.Errorf("the server's shutdown: %w", p.err)
	}
	return nil
}

// sessionCommand is the session's command: its program (claude, or the
// tests' stub), its arguments, its environment (the launcher's, with
// ARCHGM_PLAYER_ONLY=1, ARCHGM_SERVER, ENABLE_CLAUDEAI_MCP_SERVERS=false
// and archgm's folder first on PATH) and its working directory, the
// sandbox. The playtester definition, its skills and its settings reach it
// through its command line and session/ only; no other setting source is
// loaded, and no MCP server: --strict-mcp-config with no --mcp-config, and
// no claude.ai connector (spec D158). --output-format json makes it end its
// output with its closing record, which holds its cost (spec D179).
// @spec-link [[specification_playtest_launch]]
// @spec-link [[rule_playtester_plays_blind]]
func sessionCommand(o launchOptions, l layout, server string) *exec.Cmd {
	program := sessionProgram
	if o.program != "" {
		program = o.program
	}
	cmd := exec.Command(program, "-p", openingPrompt,
		"--output-format", "json",
		"--agents", filepath.Join(l.session, "agents.json"),
		"--agent", agentName,
		"--plugin-dir", filepath.Join(l.session, "plugin"),
		"--settings", filepath.Join(o.Root, settingsFile),
		"--setting-sources", "",
		"--strict-mcp-config")
	cmd.Dir = l.sandbox
	env := []string{}
	for _, kv := range os.Environ() {
		switch name, _, _ := strings.Cut(kv, "="); name {
		case "ARCHGM_PLAYER_ONLY", "ARCHGM_SERVER", "ENABLE_CLAUDEAI_MCP_SERVERS", "PATH":
		default:
			env = append(env, kv)
		}
	}
	cmd.Env = append(env, "ARCHGM_PLAYER_ONLY=1", "ARCHGM_SERVER="+server, "ENABLE_CLAUDEAI_MCP_SERVERS=false",
		"PATH="+filepath.Dir(o.Archgm)+string(os.PathListSeparator)+os.Getenv("PATH"))
	return cmd
}

// runSession runs the session, its output in session/output.log, until it
// ends, or the time limit or an interrupt of the launcher ends it: an
// interrupt, then a kill after the grace. It reports whether the time
// limit cut it.
func runSession(ctx context.Context, o launchOptions, l layout, server string) (bool, error) {
	out, err := os.Create(filepath.Join(l.session, "output.log"))
	if err != nil {
		return false, err
	}
	defer out.Close()
	cmd := sessionCommand(o, l, server)
	cmd.Stdout, cmd.Stderr = out, out
	p, err := start(cmd)
	if err != nil {
		return false, fmt.Errorf("starting the session: %w", err)
	}
	grace := sessionGrace
	if o.grace > 0 {
		grace = o.grace
	}
	limit := time.NewTimer(o.TimeLimit)
	defer limit.Stop()
	select {
	case <-p.done:
		fmt.Fprintf(o.Stdout, "playtest: the session ended (%v)\n", exitText(p.err))
		return false, nil
	case <-limit.C:
		fmt.Fprintf(o.Stdout, "playtest: the time limit, %s, is reached: ending the session\n", formatDuration(o.TimeLimit))
		p.stop(grace)
		return true, nil
	case <-ctx.Done():
		fmt.Fprintln(o.Stdout, "playtest: interrupted: ending the session")
		p.stop(grace)
		return false, nil
	}
}

// exitText is how a process exited.
func exitText(err error) string {
	if err == nil {
		return "exit status 0"
	}
	return err.Error()
}

// writePlaytest reads every save and live log in server/, as an author,
// and replaces scenarios/<id>/playtest/ with report.md (the session's, if
// it left one in the sandbox), games/<n>.save.json, summary.json and, when
// a game was won, solution.save.json; then prints the verdict.
// @spec-link [[specification_scenario_folder]]
func writePlaytest(o launchOptions, l layout, cut bool) error {
	games, err := ReadGames(l.server)
	if err != nil {
		return fmt.Errorf("reading the games: %w", err)
	}
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		return err
	}
	cost, err := sessionCost(filepath.Join(l.session, "output.log"))
	if err != nil {
		return fmt.Errorf("the session's output: %w", err)
	}
	if cost.usd != nil {
		fmt.Fprintf(o.Stdout, "playtest: the session cost %s USD, as Claude Code reports it\n", *cost.usd)
	} else {
		fmt.Fprintf(o.Stdout, "playtest: %s: cost_usd is null\n", cost.missing)
	}
	sum, err := Summarize(set, SummaryInput{Scenario: o.ID, GamesAllowed: o.Games, TimeLimit: o.TimeLimit,
		CutByLimit: cut, CostUSD: cost.usd, Games: games})
	if err != nil {
		return fmt.Errorf("the summary: %w", err)
	}
	final := filepath.Join(o.Scenarios, o.ID, "playtest")
	tmp, err := os.MkdirTemp(filepath.Dir(final), ".playtest-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.Mkdir(filepath.Join(tmp, "games"), 0o755); err != nil {
		return err
	}
	for i, g := range games {
		src := filepath.Join(l.server, "games", g.ID+".save.json")
		if err := copyFile(src, filepath.Join(tmp, "games", fmt.Sprintf("%d.save.json", i+1))); err != nil {
			return err
		}
	}
	if r := sum.ReferenceSolution; r != nil {
		if err := copyFile(filepath.Join(tmp, "games", fmt.Sprintf("%d.save.json", r.N)), filepath.Join(tmp, solutionFile)); err != nil {
			return err
		}
	}
	report := filepath.Join(l.sandbox, reportFile)
	switch err := copyFile(report, filepath.Join(tmp, reportFile)); {
	case errors.Is(err, fs.ErrNotExist):
		fmt.Fprintln(o.Stdout, "playtest: the session wrote no report.md")
	case err != nil:
		return err
	}
	data, err := encodeDocument(sum)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, summaryFile), data, 0o644); err != nil {
		return err
	}
	if err := os.RemoveAll(final); err != nil {
		return err
	}
	if err := os.Rename(tmp, final); err != nil {
		return err
	}
	fmt.Fprintf(o.Stdout, "playtest: verdict %s, %s\n", sum.Verdict, verdictText(sum))
	fmt.Fprintf(o.Stdout, "playtest: written to %s\n", final)
	return nil
}

// cost is what the session's output says of its cost: usd, the closing
// record's total_cost_usd as given, or nil with missing saying why.
type cost struct {
	usd     *json.Number
	missing string
}

// sessionCost reads the session's cost from its output: the last line that
// is a JSON object of type result, the closing record --output-format json
// ends it with, and its total_cost_usd, kept as written (spec D179). A
// session cut by the time limit or crashed leaves no record, or one without
// the figure.
// @spec-link [[rule_playtest_records_its_cost]]
func sessionCost(path string) (cost, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return cost{}, err
	}
	lines := strings.Split(string(data), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		var record struct {
			Type         string       `json:"type"`
			TotalCostUSD *json.Number `json:"total_cost_usd"`
		}
		if json.Unmarshal([]byte(lines[i]), &record) != nil || record.Type != "result" {
			continue
		}
		if record.TotalCostUSD == nil {
			return cost{missing: "the session's closing record holds no total_cost_usd"}, nil
		}
		return cost{usd: record.TotalCostUSD}, nil
	}
	return cost{missing: "the session left no closing record"}, nil
}

// verdictText says what the verdict rests on.
func verdictText(s *Summary) string {
	switch {
	case s.ReferenceSolution != nil && s.ReferenceSolution.Flagged:
		return fmt.Sprintf("reference solution game %d, flagged: every win dodged an event", s.ReferenceSolution.N)
	case s.ReferenceSolution != nil:
		return fmt.Sprintf("reference solution game %d", s.ReferenceSolution.N)
	case s.Verdict == VerdictNotViable:
		return fmt.Sprintf("all %d games lost", s.GamesAllowed)
	case s.CutByLimit:
		return "the time limit cut the playtest: run it again with more time"
	default:
		return "the session ended before the games ran out: read its report"
	}
}

// encodeDocument is a document as archgm writes one: indented by two
// spaces, HTML escaping off, a final newline.
func encodeDocument(d any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(d); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// copyFile copies the file at src to dst.
func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}
