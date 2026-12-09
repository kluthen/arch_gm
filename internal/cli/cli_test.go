package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func run(args ...string) (status int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	status = Run(args, &out, &errOut)
	return status, out.String(), errOut.String()
}

// @test-link [[module_cli_commands]]
func TestVersionPrintsEngineAndAPIVersions(t *testing.T) {
	status, stdout, stderr := run("version")
	if status != 0 {
		t.Fatalf("status = %d, want 0 (stderr %q)", status, stderr)
	}
	// What archgm version printed before its constants moved to
	// internal/version (spec D80).
	want := "engine 0.1.0\napi 1\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

// @test-link [[module_cli_commands]]
func TestVersionRejectsArguments(t *testing.T) {
	status, _, stderr := run("version", "extra")
	if status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
	if !strings.Contains(stderr, "usage: archgm version") {
		t.Fatalf("stderr %q does not give the command's usage", stderr)
	}
}

// @test-link [[module_cli_commands]]
func TestUnknownCommandPrintsUsageAndExits2(t *testing.T) {
	status, stdout, stderr := run("no-such-command")
	if status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want nothing", stdout)
	}
	if !strings.Contains(stderr, `unknown command "no-such-command"`) || !strings.Contains(stderr, "usage: archgm <command>") {
		t.Fatalf("stderr %q does not name the command and give the usage", stderr)
	}
	if !strings.Contains(stderr, "version") {
		t.Fatalf("usage %q does not list the commands", stderr)
	}
}

// @test-link [[module_cli_commands]]
func TestNoCommandPrintsUsageAndExits2(t *testing.T) {
	status, _, stderr := run()
	if status != 2 || !strings.Contains(stderr, "usage: archgm <command>") {
		t.Fatalf("status = %d, stderr %q; want 2 and the usage", status, stderr)
	}
}

// @test-link [[module_cli_commands]]
func TestUnknownCommandInGroupExits2(t *testing.T) {
	saved := commands
	t.Cleanup(func() { commands = saved })
	commands = append(commands[:len(commands):len(commands)], command{group: "game", name: "stub", summary: "test", run: func(command, []string, *env) int { return 0 }})

	if status, _, stderr := run("game", "nope"); status != 2 || !strings.Contains(stderr, `unknown command "game nope"`) {
		t.Fatalf("status = %d, stderr %q; want 2 naming the command", status, stderr)
	}
	if status, _, _ := run("game", "stub"); status != 0 {
		t.Fatalf("game stub: status = %d, want 0", status)
	}
}

// @test-link [[module_cli_commands]]
func TestHelpPrintsUsageAndExits0(t *testing.T) {
	for _, arg := range []string{"help", "-h", "--help"} {
		status, stdout, _ := run(arg)
		if status != 0 || !strings.Contains(stdout, "usage: archgm <command>") {
			t.Fatalf("%s: status = %d, stdout %q; want 0 and the usage", arg, status, stdout)
		}
	}
}

// @test-link [[module_cli_commands]]
func TestCommandTableHasNoDuplicates(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range commands {
		key := c.group + " " + c.name
		if seen[key] {
			t.Fatalf("command %q registered twice", strings.TrimSpace(key))
		}
		seen[key] = true
		if c.name == "" || c.summary == "" || c.run == nil {
			t.Fatalf("command %q is incomplete", strings.TrimSpace(key))
		}
	}
}

// archgm schema scenario prints the committed schema: generated from the
// binary's registries, v0.1's entries, so crash is the one event kind
// admitted.
//
// @test-link [[rule_scenario_schema_generated]]
// @test-link [[req_headless_tools]]
func TestSchemaScenarioIsTheCommittedFile(t *testing.T) {
	status, stdout, stderr := run("schema", "scenario")
	if status != 0 {
		t.Fatalf("status = %d, want 0 (stderr %q)", status, stderr)
	}
	committed, err := os.ReadFile("../../schema/scenario-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if stdout != string(committed) {
		t.Fatalf("schema/scenario-v1.schema.json differs from archgm schema scenario: run make generate")
	}
	var sch struct {
		Properties struct {
			Events struct {
				Items struct {
					Properties struct {
						Kind struct {
							Enum []string `json:"enum"`
						} `json:"kind"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"events"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(committed, &sch); err != nil {
		t.Fatal(err)
	}
	if kinds := sch.Properties.Events.Items.Properties.Kind.Enum; len(kinds) != 1 || kinds[0] != "crash" {
		t.Fatalf("event kinds admitted: %v, want [crash]", kinds)
	}
}

// archgm schema save prints the committed save schema.
//
// @test-link [[entity_save_document]]
func TestSchemaSaveIsTheCommittedFile(t *testing.T) {
	status, stdout, stderr := run("schema", "save")
	if status != 0 {
		t.Fatalf("status = %d, want 0 (stderr %q)", status, stderr)
	}
	committed, err := os.ReadFile("../../schema/save-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if stdout != string(committed) {
		t.Fatalf("schema/save-v1.schema.json differs from archgm schema save: run make generate")
	}
}

// archgm schema validation-report prints the committed report schema.
//
// @test-link [[entity_validation_report]]
// @test-link [[req_headless_tools]]
func TestSchemaValidationReportIsTheCommittedFile(t *testing.T) {
	status, stdout, stderr := run("schema", "validation-report")
	if status != 0 {
		t.Fatalf("status = %d, want 0 (stderr %q)", status, stderr)
	}
	committed, err := os.ReadFile("../../schema/validation-report-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if stdout != string(committed) {
		t.Fatalf("schema/validation-report-v1.schema.json differs from archgm schema validation-report: run make generate")
	}
}

// archgm schema stream prints the committed stream schema.
//
// @test-link [[specification_state_stream]]
// @test-link [[req_state_stream]]
func TestSchemaStreamIsTheCommittedFile(t *testing.T) {
	status, stdout, stderr := run("schema", "stream")
	if status != 0 {
		t.Fatalf("status = %d, want 0 (stderr %q)", status, stderr)
	}
	committed, err := os.ReadFile("../../schema/stream-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if stdout != string(committed) {
		t.Fatalf("schema/stream-v1.schema.json differs from archgm schema stream: run make generate")
	}
}

// @test-link [[module_cli_commands]]
func TestSchemaRefusesUnknownDocumentAndMissingArgument(t *testing.T) {
	status, _, stderr := run("schema", "savegame")
	if status != 2 || !strings.Contains(stderr, `unknown schema "savegame"; this engine knows: api, save, scenario, stream, validation-report`) {
		t.Fatalf("status = %d, stderr %q", status, stderr)
	}
	status, _, stderr = run("schema")
	if status != 2 || !strings.Contains(stderr, "usage: archgm schema <api|scenario|save|stream|validation-report>") {
		t.Fatalf("status = %d, stderr %q", status, stderr)
	}
}
