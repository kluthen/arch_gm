package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/live"
)

// buildArchgm builds archgm into dir/bin and returns its path.
func buildArchgm(t *testing.T, dir string) string {
	t.Helper()
	bin := filepath.Join(dir, "bin", "archgm")
	out, err := exec.Command("go", "build", "-o", bin, "github.com/kluthen/arch_gm/cmd/archgm").CombinedOutput()
	if err != nil {
		t.Fatalf("building archgm: %v\n%s", err, out)
	}
	return bin
}

// writeFiles writes each file, by its path under root.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// fixtureRoot is a repository root for a launch: the playtester's
// definition, skills and settings, stand-ins, and a scenarios folder
// holding the fixture.
func fixtureRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	scenario, err := os.ReadFile(fixtureScenario)
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, root, map[string]string{
		agentFile:                                "---\nname: playtester\ndescription: \"Plays a scenario blind\"\ntools: Bash, Read, Write\nmodel: opus\n---\n\nYou are the playtester.\n",
		settingsFile:                             "{}\n",
		".claude/skills/playtest/SKILL.md":       "---\nname: playtest\ndescription: the procedure\n---\n",
		".claude/skills/player-cli/SKILL.md":     "---\nname: player-cli\ndescription: the commands\n---\n",
		".claude/skills/player-cli/reference.md": "the reference\n",
		"scenarios/few-days/scenario.yaml":       string(scenario),
	})
	return root
}

// stubScript is the session's stub: it records where it started, what the
// sandbox held and what it was given, creates and joins a game through
// archgm game, and outlives any time limit.
const stubScript = `#!/bin/sh
out="$PLAYTEST_STUB_OUT"
{
  echo "dir=$(pwd)"
  echo "files=$(ls -A | tr '\n' ' ')"
  echo "player_only=$ARCHGM_PLAYER_ONLY"
  echo "claudeai_mcp=$ENABLE_CLAUDEAI_MCP_SERVERS"
  echo "server=$ARCHGM_SERVER"
  echo "archgm=$(command -v archgm)"
  echo "args=$*"
} > "$out"
game=$(archgm game new --json | sed -n 's/.*"id": *"\([^"]*\)".*/\1/p')
archgm game join --game "$game" >> "$out" 2>&1 && echo "joined=$game" >> "$out"
exec sleep 300
`

// The smoke run: the launch path with a stub in place of the Claude Code
// session, on the three-day fixture with a short time limit, writing into
// a temporary scenarios folder.
//
// @test-link [[specification_playtest_launch]]
// @test-link [[req_playtest_launcher]]
// @test-link [[rule_playtest_mode_server]]
// @test-link [[rule_playtester_plays_blind]]
func TestSmokeRun(t *testing.T) {
	if testing.Short() {
		t.Skip("the smoke run builds archgm and runs a server")
	}
	root := fixtureRoot(t)
	archgm := buildArchgm(t, root)
	stub := filepath.Join(root, "stub.sh")
	stubOut := filepath.Join(root, "stub.out")
	writeFiles(t, root, map[string]string{"stub.sh": stubScript})
	t.Setenv("PLAYTEST_STUB_OUT", stubOut)

	var stdout bytes.Buffer
	o := launchOptions{ID: "few-days", Games: 3, TimeLimit: 4 * time.Second, Root: root,
		Scenarios: filepath.Join(root, "scenarios"), Archgm: archgm, Stdout: &stdout, Stderr: &stdout,
		program: stub, grace: 2 * time.Second}
	begun := time.Now()
	if err := launch(context.Background(), o); err != nil {
		t.Fatalf("launch: %v\n%s", err, stdout.String())
	}
	if took := time.Since(begun); took > time.Minute {
		t.Errorf("the launch took %s: the stub was not ended at the limit", took)
	}
	t.Logf("launcher output:\n%s", stdout.String())

	dir := filepath.Join(root, playtestRoot, "few-days-1")
	sandbox := readSandboxPath(t, dir)
	seen := readStubOut(t, stubOut)
	if seen["dir"] != sandbox {
		t.Errorf("the stub started in %q, want the sandbox %q", seen["dir"], sandbox)
	}
	if strings.HasPrefix(sandbox, root+string(filepath.Separator)) {
		t.Errorf("the sandbox %s is inside the repository %s", sandbox, root)
	}
	if !strings.Contains(stdout.String(), "sandbox "+sandbox) {
		t.Errorf("the sandbox's path was not printed:\n%s", stdout.String())
	}
	if seen["files"] != briefingFile+" " {
		t.Errorf("the sandbox held %q at the start, want only %s", seen["files"], briefingFile)
	}
	const wantBriefing = "# Ten customers, one server, three days\n\nYou run Ledgerly, invoicing for small bakeries...\n"
	if text, err := os.ReadFile(filepath.Join(sandbox, briefingFile)); err != nil || string(text) != wantBriefing {
		t.Errorf("the sandbox's %s is %q (%v), want %q", briefingFile, text, err, wantBriefing)
	}
	if seen["player_only"] != "1" {
		t.Errorf("ARCHGM_PLAYER_ONLY=%q, want 1", seen["player_only"])
	}
	if seen["claudeai_mcp"] != "false" {
		t.Errorf("ENABLE_CLAUDEAI_MCP_SERVERS=%q, want false", seen["claudeai_mcp"])
	}
	if !regexp.MustCompile(`^http://127\.0\.0\.1:[1-9][0-9]*$`).MatchString(seen["server"]) {
		t.Errorf("ARCHGM_SERVER=%q, want a loopback port", seen["server"])
	}
	if seen["archgm"] != archgm {
		t.Errorf("archgm on the stub's PATH is %q, want %q", seen["archgm"], archgm)
	}
	session := filepath.Join(dir, "session")
	for _, want := range []string{"-p ", "--agents " + filepath.Join(session, "agents.json"), "--agent playtester",
		"--plugin-dir " + filepath.Join(session, "plugin"), "--settings " + filepath.Join(root, settingsFile), "--setting-sources",
		"--strict-mcp-config"} {
		if !strings.Contains(seen["args"], want) {
			t.Errorf("the stub's arguments %q lack %q", seen["args"], want)
		}
	}
	if strings.Contains(seen["args"], "--mcp-config") {
		t.Errorf("the stub's arguments %q name an --mcp-config", seen["args"])
	}
	if seen["joined"] != "few-days-1" {
		t.Fatalf("the stub did not create and join a game: %q", seen)
	}

	// The server shut down normally: shutdown in the game's live log.
	lines, err := readLiveLog(live.LogPath(filepath.Join(dir, "server"), "few-days-1"))
	if err != nil || len(lines) == 0 {
		t.Fatalf("the game's live log: %v, %d lines", err, len(lines))
	}
	if last := lines[len(lines)-1]; last.Event != live.LogLeave || last.Reason != "shutdown" {
		t.Errorf("the live log's last line is %+v, want a leave for shutdown", last)
	}

	// The playtest's files: the summary and the game's save, which replays
	// with --verify; no report, no solution.
	out := filepath.Join(root, "scenarios", "few-days", "playtest")
	data, err := os.ReadFile(filepath.Join(out, summaryFile))
	if err != nil {
		t.Fatal(err)
	}
	var sum Summary
	if err := json.Unmarshal(data, &sum); err != nil {
		t.Fatal(err)
	}
	if sum.Verdict != VerdictInconclusive || !sum.CutByLimit || sum.TimeLimit != "4s" || sum.GamesAllowed != 3 || len(sum.Games) != 1 {
		t.Errorf("summary: %s", data)
	} else if g := sum.Games[0]; !g.Played || !g.CutByLimit || g.LeftMidGame || g.Outcome != nil || g.RealTime <= 0 {
		t.Errorf("game 1: %+v", g)
	}
	saveFile := filepath.Join(out, "games", "1.save.json")
	if out, err := exec.Command(archgm, "replay", "--verify", saveFile).CombinedOutput(); err != nil {
		t.Errorf("archgm replay --verify games/1.save.json: %v\n%s", err, out)
	}
	for _, absent := range []string{reportFile, solutionFile} {
		if _, err := os.Stat(filepath.Join(out, absent)); !os.IsNotExist(err) {
			t.Errorf("%s written: %v", absent, err)
		}
	}
	if !strings.Contains(stdout.String(), "verdict inconclusive") {
		t.Errorf("the verdict was not printed:\n%s", stdout.String())
	}
	// The session cut by the limit left no closing record: no cost.
	if sum.CostUSD != nil || !strings.Contains(stdout.String(), "playtest: the session left no closing record: cost_usd is null\n") {
		t.Errorf("cost_usd %v, launcher output:\n%s", sum.CostUSD, stdout.String())
	}
}

// The session's command line is v0.1's with --output-format json added.
//
// @test-link [[specification_playtest_launch]]
// @test-link [[rule_playtest_records_its_cost]]
func TestSessionCommand(t *testing.T) {
	o := launchOptions{Root: "/repo", Archgm: "/repo/bin/archgm"}
	l := layout{sandbox: "/tmp/sandbox", session: "/repo/.playtest/few-days-1/session"}
	cmd := sessionCommand(o, l, "http://127.0.0.1:1")
	want := []string{sessionProgram, "-p", openingPrompt,
		"--output-format", "json",
		"--agents", l.session + "/agents.json",
		"--agent", agentName,
		"--plugin-dir", l.session + "/plugin",
		"--settings", "/repo/" + settingsFile,
		"--setting-sources", "",
		"--strict-mcp-config"}
	if !slices.Equal(cmd.Args, want) {
		t.Errorf("the session's arguments are\n%q, want\n%q", cmd.Args, want)
	}
}

// The session's cost, from a stub's closing record, reaches summary.json
// as given; with a record without the figure, or none, cost_usd is null and
// the launcher says so.
//
// @test-link [[rule_playtest_records_its_cost]]
// @test-link [[entity_playtest_summary]]
func TestSessionCost(t *testing.T) {
	noise := `echo "a line on stderr" >&2` + "\n"
	for _, c := range []struct {
		name, output, want, line string
	}{
		{"record", noise + `echo '{"type":"result","subtype":"success","is_error":false,"total_cost_usd":0.4213370000000001,"num_turns":12}'`,
			`"cost_usd": 0.4213370000000001,`, "playtest: the session cost 0.4213370000000001 USD, as Claude Code reports it\n"},
		{"no figure", noise + `echo '{"type":"result","subtype":"error_during_execution","is_error":true}'`,
			`"cost_usd": null,`, "playtest: the session's closing record holds no total_cost_usd: cost_usd is null\n"},
		{"none", noise + `echo '{"type":"other","total_cost_usd":1}'; echo 'crashed'`,
			`"cost_usd": null,`, "playtest: the session left no closing record: cost_usd is null\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := fixtureRoot(t)
			writeFiles(t, root, map[string]string{"stub.sh": "#!/bin/sh\n" + c.output + "\n"})
			var stdout bytes.Buffer
			o := launchOptions{ID: "few-days", Games: 3, TimeLimit: time.Minute, Root: root,
				Scenarios: filepath.Join(root, "scenarios"), Archgm: filepath.Join(root, "bin", "archgm"),
				Stdout: &stdout, Stderr: &stdout, program: filepath.Join(root, "stub.sh")}
			l, err := makeLayout(o)
			if err != nil {
				t.Fatal(err)
			}
			readSandboxPath(t, l.dir)
			if cut, err := runSession(context.Background(), o, l, "http://127.0.0.1:1"); err != nil || cut {
				t.Fatalf("runSession: cut %v, %v", cut, err)
			}
			if err := writePlaytest(o, l, false); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(root, "scenarios", "few-days", "playtest", summaryFile))
			if err != nil || !strings.Contains(string(data), c.want) {
				t.Errorf("summary.json lacks %s (%v):\n%s", c.want, err, data)
			}
			if !strings.Contains(stdout.String(), c.line) {
				t.Errorf("the launcher's output lacks %q:\n%s", c.line, stdout.String())
			}
		})
	}
}

// readSandboxPath reads the sandbox's path from a playtest's sandbox.path,
// and removes the sandbox when the test ends.
func readSandboxPath(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, sandboxPath))
	if err != nil {
		t.Fatal(err)
	}
	sandbox := strings.TrimSuffix(string(data), "\n")
	if sandbox == "" || !filepath.IsAbs(sandbox) {
		t.Fatalf("%s holds %q, want an absolute path", sandboxPath, data)
	}
	t.Cleanup(func() { os.RemoveAll(sandbox) })
	return sandbox
}

// readStubOut reads the stub's key=value lines.
func readStubOut(t *testing.T, path string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the stub left no record: %v", err)
	}
	seen := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		if k, v, ok := strings.Cut(sc.Text(), "="); ok {
			seen[k] = v
		}
	}
	return seen
}

// A second launch of the same scenario takes the next k, and replaces the
// scenario's playtest/ whole.
//
// @test-link [[specification_playtest_launch]]
func TestLayoutNextK(t *testing.T) {
	root := fixtureRoot(t)
	o := launchOptions{ID: "few-days", Root: root, Scenarios: filepath.Join(root, "scenarios")}
	writeFiles(t, root, map[string]string{".playtest/few-days-1/x": "", ".playtest/few-days-7/x": "", ".playtest/other-9/x": ""})
	l, err := makeLayout(o)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, playtestRoot, "few-days-8"); l.dir != want {
		t.Errorf("the layout is %s, want %s", l.dir, want)
	}
	if got := readSandboxPath(t, l.dir); got != l.sandbox {
		t.Errorf("%s holds %s, want the sandbox %s", sandboxPath, got, l.sandbox)
	}
	if strings.HasPrefix(l.sandbox, root+string(filepath.Separator)) {
		t.Errorf("the sandbox %s is inside the repository %s", l.sandbox, root)
	}
	entries, err := os.ReadDir(l.sandbox)
	if err != nil || len(entries) != 1 || entries[0].Name() != briefingFile {
		t.Errorf("the sandbox holds %v (%v), want only %s", entries, err, briefingFile)
	}
	for _, d := range []string{l.server, l.session} {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			t.Errorf("%s: %v", d, err)
		}
	}
}

// The session is handed the playtester definition as a session agent and
// its skills as a plugin in session/, nothing in the sandbox.
//
// @test-link [[specification_playtest_launch]]
// @test-link [[rule_playtester_plays_blind]]
func TestPrepareSession(t *testing.T) {
	root := fixtureRoot(t)
	o := launchOptions{ID: "few-days", Root: root, Scenarios: filepath.Join(root, "scenarios")}
	l, err := makeLayout(o)
	if err != nil {
		t.Fatal(err)
	}
	readSandboxPath(t, l.dir)
	if err := prepareSession(o, l); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(l.session, "agents.json"))
	if err != nil {
		t.Fatal(err)
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal(data, &agents); err != nil {
		t.Fatal(err)
	}
	a := agents[agentName]
	if a["description"] != "Plays a scenario blind" || a["prompt"] != "You are the playtester." || a["model"] != "opus" ||
		len(a["tools"].([]any)) != 3 {
		t.Errorf("agents.json: %s", data)
	}
	for _, f := range []string{"plugin/.claude-plugin/plugin.json", "plugin/skills/playtest/SKILL.md",
		"plugin/skills/player-cli/SKILL.md", "plugin/skills/player-cli/reference.md"} {
		if _, err := os.Stat(filepath.Join(l.session, f)); err != nil {
			t.Errorf("session/%s: %v", f, err)
		}
	}
	// The plugin copy's player-cli/SKILL.md ends with its reference; the
	// repository's stays as written.
	skill, err := os.ReadFile(filepath.Join(l.session, "plugin/skills/player-cli/SKILL.md"))
	if want := "---\nname: player-cli\ndescription: the commands\n---\n\nthe reference\n"; err != nil || string(skill) != want {
		t.Errorf("the plugin's player-cli/SKILL.md is %q (%v), want %q", skill, err, want)
	}
	if orig, _ := os.ReadFile(filepath.Join(root, ".claude/skills/player-cli/SKILL.md")); strings.Contains(string(orig), "the reference") {
		t.Errorf("the repository's player-cli/SKILL.md was changed: %q", orig)
	}
	if entries, _ := os.ReadDir(l.sandbox); len(entries) != 1 {
		t.Errorf("the sandbox holds %v, want only %s", entries, briefingFile)
	}
	if _, err := sessionAgent([]byte("no front matter\n")); err == nil {
		t.Errorf("an agent file with no front matter was read")
	}
}

// Usage errors exit 2 before anything is created: the games outside 3 to
// 5, a time limit that is no duration, a scenario with no folder, no
// scenario.yaml or one that does not load.
//
// @test-link [[specification_playtest_launch]]
func TestUsageErrors(t *testing.T) {
	root := fixtureRoot(t)
	writeFiles(t, root, map[string]string{
		"scenarios/broken/scenario.yaml": "format: archgm/scenario\nversion: 1\nid: broken\n",
		"scenarios/empty/notes.md":       "no scenario here\n",
	})
	t.Chdir(root)
	for _, args := range [][]string{
		{}, {"few-days", "extra"}, {"few-days", "--games", "2"}, {"few-days", "--games", "6"},
		{"few-days", "--time-limit", "3 hours"}, {"few-days", "--time-limit", "0s"}, {"Few_Days"},
		{"none"}, {"empty"}, {"broken"}, {"--bogus", "few-days"},
	} {
		var stderr bytes.Buffer
		if status := run(context.Background(), args, &stderr, &stderr); status != exitUsage {
			t.Errorf("playtest %q: status %d, want 2\n%s", args, status, stderr.String())
		}
	}
	if _, err := os.Stat(filepath.Join(root, playtestRoot)); !os.IsNotExist(err) {
		t.Errorf("a usage error created %s: %v", playtestRoot, err)
	}
	o, ok := parseArgs([]string{"--time-limit", "1h30m", "few-days", "--games", "4"}, &bytes.Buffer{})
	if !ok || o.ID != "few-days" || o.Games != 4 || o.TimeLimit != 90*time.Minute {
		t.Errorf("flags after the id: %+v, %v", o, ok)
	}
	if o, ok := parseArgs([]string{"few-days"}, &bytes.Buffer{}); !ok || o.Games != 5 || o.TimeLimit != 3*time.Hour {
		t.Errorf("the defaults: %+v, %v", o, ok)
	}
}

// The launcher reads a hardware scenario's briefing with the catalogue and
// starts archgm serve with it: the server answers, and a game of the
// scenario starts on it.
//
// @test-link [[specification_playtest_launch]]
// @test-link [[specification_hardware_directory]]
func TestServerStartsOnAHardwareScenario(t *testing.T) {
	if testing.Short() {
		t.Skip("builds archgm and runs a server")
	}
	root := t.TempDir()
	archgm := buildArchgm(t, root)
	text, err := os.ReadFile("../../testdata/scenarios/valid/hardware-minimal/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"scenarios/hardware-minimal/scenario.yaml": string(text)}
	models, err := filepath.Glob("../../hardware/*.yaml")
	if err != nil || len(models) == 0 {
		t.Fatalf("the catalogue's files: %v, %v", models, err)
	}
	for _, m := range models {
		data, err := os.ReadFile(m)
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.Join("hardware", filepath.Base(m))] = string(data)
	}
	writeFiles(t, root, files)
	o := launchOptions{ID: "hardware-minimal", Games: 1, Root: root, Scenarios: filepath.Join(root, "scenarios"),
		Hardware: filepath.Join(root, "hardware"), Archgm: archgm}

	if text, err := briefing(o.Scenarios, o.Hardware, o.ID); err != nil || !strings.HasPrefix(text, "# A server in the office\n") {
		t.Fatalf("the briefing %q: %v", text, err)
	}
	l, err := makeLayout(o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(l.sandbox); err != nil {
			t.Error(err)
		}
	})
	server, url, err := startServer(o, l)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := stopServer(server); err != nil {
			t.Error(err)
		}
	}()
	cmd := exec.Command(archgm, "game", "new", "--json")
	cmd.Env = append(os.Environ(), "ARCHGM_SERVER="+url)
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), `"hardware-minimal-1"`) {
		t.Errorf("archgm game new on the hardware scenario: %v\n%s", err, out)
	}
}
