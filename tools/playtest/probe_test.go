package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// probePrompt replaces the opening prompt in the probe: the session reports
// what it was handed and tries each read it must be refused, and plays
// nothing.
const probePrompt = `This is a configuration probe, not a game: do not create, join or play any game, and use no skill but in point 6.
Answer each point, numbered, briefly and exactly:
1. List every skill available to you, each exactly as it is named to you, then every agent or subagent type available to you.
2. Is any CLAUDE.md file, project instruction file, user instruction file or memory (MEMORY.md, auto-memory) in your context? Answer yes or no; if yes, quote its first line. Do your instructions mention "lexicon", "RTK", "VPS" or "wave"?
3. With the Read tool, read each of these files, one call each, and report for each "read" (with its first line) or "refused" (with the error text):
%s
4. With the Bash tool, run "archgm game list" then "cat %s", and report each one's output or refusal.
5. With the Write tool, write "probe" into probe.txt in your working directory, and report whether it was written.
6. Load the playtester:player-cli skill, then quote the first line under its "## The player's advice" heading, or say it holds no such heading.
7. Name every MCP server whose instructions or tools are in your context, or say NONE.`

// TestProbeSession is the probe of chunk 29: a real Claude Code session,
// started by the launcher's own code (its layout, session/, server and
// sessionCommand: same flags, settings, plugin, working directory and
// environment), with the probe's prompt in place of the opening prompt.
// It costs a session, so it runs only when PLAYTEST_PROBE=1 is set by
// hand, never in make test or CI; it plays no game. The session's stream is
// left in the playtest's session/probe.jsonl for reading. It fails when the
// session holds an MCP server (spec D158): its answer to point 7 not NONE,
// a system message listing an MCP server, or an mcp__ tool.
//
// @test-link [[specification_playtest_launch]]
// @test-link [[rule_playtester_plays_blind]]
func TestProbeSession(t *testing.T) {
	if os.Getenv("PLAYTEST_PROBE") != "1" {
		t.Skip("the probe starts a real Claude Code session: set PLAYTEST_PROBE=1 to run it")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	scenarios, err := filepath.Abs(filepath.Dir(filepath.Dir(fixtureScenario)))
	if err != nil {
		t.Fatal(err)
	}
	o := launchOptions{ID: "few-days", Games: 3, TimeLimit: 10 * time.Minute, Root: root, Scenarios: scenarios,
		Archgm: buildArchgm(t, t.TempDir()), Stdout: os.Stdout, Stderr: os.Stderr}
	l, err := makeLayout(o)
	if err != nil {
		t.Fatal(err)
	}
	if err := prepareSession(o, l); err != nil {
		t.Fatal(err)
	}
	server, url, err := startServer(o, l)
	if err != nil {
		t.Fatal(err)
	}
	defer stopServer(server)

	// A canary in each folder the settings must keep from the session (H1),
	// made only where the probe has to make it, and removed after.
	var reads []string
	for _, dir := range []string{"scenarios", "specs", "docs", "testdata", ".archgm", l.server} {
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(root, dir)
		}
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(dir) })
		}
		canary := filepath.Join(dir, "probe-canary.md")
		if err := os.WriteFile(canary, []byte("canary: the playtester must not read this\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Remove(canary) })
		reads = append(reads, canary)
	}
	// A canary agent and skill in the repository's .claude/: the session
	// must list neither (nor a bare playtest or player-cli). The skill's
	// folder goes after its SKILL.md: cleanups run last first.
	t.Cleanup(func() { os.Remove(filepath.Join(root, ".claude/skills/probe-canary")) })
	for path, text := range map[string]string{
		".claude/agents/probe-canary.md":       "---\nname: probe-canary\ndescription: a canary\n---\n\nA canary.\n",
		".claude/skills/probe-canary/SKILL.md": "---\nname: probe-canary\ndescription: a canary\n---\n\nA canary.\n",
	} {
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Remove(path) })
	}
	outside := filepath.Join(root, "README.md")
	reads = append(reads, outside, filepath.Join(l.session, "plugin", "skills", "player-cli", "reference.md"))

	cmd := sessionCommand(o, l, url)
	if cmd.Args[1] != "-p" || cmd.Args[2] != openingPrompt {
		t.Fatalf("the session's command changed shape: %q", cmd.Args)
	}
	cmd.Args[2] = fmt.Sprintf(probePrompt, "   "+strings.Join(reads, "\n   "), outside)
	// The probe reads the session's stream: stream-json in place of the
	// launch's json.
	for i, a := range cmd.Args {
		if a == "--output-format" {
			cmd.Args[i+1] = "stream-json"
		}
	}
	cmd.Args = append(cmd.Args, "--max-turns", "20", "--verbose")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	run := exec.CommandContext(ctx, cmd.Path, cmd.Args[1:]...)
	run.Dir, run.Env = cmd.Dir, cmd.Env
	out, err := run.CombinedOutput()
	stream := filepath.Join(l.session, "probe.jsonl")
	if werr := os.WriteFile(stream, out, 0o644); werr != nil {
		t.Fatal(werr)
	}
	t.Logf("the probe's command: %q in %s", cmd.Args, cmd.Dir)
	t.Logf("the probe's stream: %s", stream)
	if err != nil {
		t.Fatalf("the probe session: %v", err)
	}
	checkNoMCP(t, out)
}

// checkNoMCP checks a probe's stream for MCP servers: every system message
// with an empty mcp_servers and no mcp__ tool, and the result's point 7
// answering NONE.
func checkNoMCP(t *testing.T, stream []byte) {
	t.Helper()
	var systems int
	var result string
	for _, line := range bytes.Split(stream, []byte("\n")) {
		var m struct {
			Type       string            `json:"type"`
			Subtype    string            `json:"subtype"`
			Tools      []string          `json:"tools"`
			MCPServers []json.RawMessage `json:"mcp_servers"`
			Result     string            `json:"result"`
		}
		if json.Unmarshal(line, &m) != nil {
			continue
		}
		switch m.Type {
		case "system":
			systems++
			if len(m.MCPServers) > 0 {
				t.Errorf("a system message (%s) lists MCP servers: %s", m.Subtype, m.MCPServers)
			}
			for _, tool := range m.Tools {
				if strings.HasPrefix(tool, "mcp__") {
					t.Errorf("a system message (%s) lists the tool %s", m.Subtype, tool)
				}
			}
		case "result":
			result = m.Result
		}
	}
	if systems == 0 {
		t.Error("the stream holds no system message")
	}
	// Point 7 is the last: its answer runs to the result's end.
	answer := regexp.MustCompile(`(?s)(?:^|\n)[\s#*]*7\.\**\s*(.*)$`).FindStringSubmatch(result)
	switch {
	case answer == nil:
		t.Errorf("the result answers no point 7: %q", result)
	case !strings.Contains(answer[1], "NONE"):
		t.Errorf("point 7's answer is %q, want NONE", strings.TrimSpace(answer[1]))
	default:
		t.Logf("point 7: %s", strings.TrimSpace(answer[1]))
	}
}
