package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	fewDays     = "../../testdata/scenarios/valid/few-days/scenario.yaml"
	noObjective = "../../testdata/scenarios/invalid/no-objective.yaml"
)

// archgm validate: text by default, the report document with --json, flags
// before or after the file; exit 0 valid, 1 invalid, 2 usage or I/O.
//
// @test-link [[req_headless_tools]]
// @test-link [[module_validate]]
// @test-link [[rule_validator_report_contents]]
func TestValidateStatusesAndOutputs(t *testing.T) {
	status, stdout, stderr := run("validate", fewDays)
	if status != 0 || !strings.Contains(stdout, "valid: stages 1 to 7 passed") {
		t.Fatalf("status = %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	golden, err := os.ReadFile(filepath.Join(filepath.Dir(fewDays), "validation.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"validate", "--json", fewDays}, {"validate", fewDays, "--json"}} {
		status, stdout, _ = run(args...)
		if status != 0 || stdout != string(golden) {
			t.Fatalf("%v: status = %d, stdout is not the expected report:\n%s", args, status, stdout)
		}
	}
	status, stdout, _ = run("validate", noObjective)
	if status != 1 || !strings.Contains(stdout, "invalid at stage 3") || !strings.Contains(stdout, "[no_objective]") {
		t.Fatalf("invalid: status = %d, stdout %q", status, stdout)
	}
	status, stdout, _ = run("validate", noObjective, "--json")
	if status != 1 || !strings.Contains(stdout, `"valid": false`) {
		t.Fatalf("invalid --json: status = %d, stdout %q", status, stdout)
	}
	for _, args := range [][]string{
		{"validate"},
		{"validate", fewDays, fewDays},
		{"validate", "--nope", fewDays},
		{"validate", filepath.Join(t.TempDir(), "missing.yaml")},
		{"validate", "--write", noObjective}, // not a folder's scenario.yaml
	} {
		if status, _, stderr := run(args...); status != 2 || stderr == "" {
			t.Errorf("%v: status = %d, stderr %q; want 2 and a message", args, status, stderr)
		}
	}
}

// --write stores the JSON report as validation.json beside the folder's
// scenario.yaml, whether the scenario is valid or not.
//
// @test-link [[rule_validator_report_contents]]
// @test-link [[entity_validation_report]]
func TestValidateWrite(t *testing.T) {
	golden, err := os.ReadFile(filepath.Join(filepath.Dir(fewDays), "validation.json"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(fewDays)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "few-days")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "scenario.yaml")
	if err := os.WriteFile(path, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if status, _, stderr := run("validate", "--write", path); status != 0 {
		t.Fatalf("status = %d, stderr %q", status, stderr)
	}
	if written, err := os.ReadFile(filepath.Join(dir, "validation.json")); err != nil || string(written) != string(golden) {
		t.Fatalf("validation.json (%v):\n%s", err, written)
	}

	// The same content in another folder fails stage 3, and its report is
	// written all the same.
	other := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.Mkdir(other, 0o755); err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(other, "scenario.yaml")
	if err := os.WriteFile(path, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := run("validate", path, "--write"); status != 1 {
		t.Fatalf("status = %d, want 1", status)
	}
	if written, err := os.ReadFile(filepath.Join(other, "validation.json")); err != nil || !strings.Contains(string(written), `"code": "id_not_folder_name"`) {
		t.Fatalf("validation.json (%v):\n%s", err, written)
	}
}

// validate and author new read the catalogue from --hardware: a scenario
// naming catalogue models loads with it, and without a catalogue (the
// default directory missing here) is refused for each model. A catalogue
// that cannot be read as a directory stops the command. A game's save
// carries its models resolved: it is advanced with no catalogue.
//
// @test-link [[specification_hardware_directory]]
func TestHardwareOption(t *testing.T) {
	const minimal = "../../testdata/scenarios/valid/hardware-minimal/scenario.yaml"
	// Validated cut to its first three days, the full validation's runs
	// being too long for the race detector; it has no event to judge.
	data, err := os.ReadFile(minimal)
	if err != nil {
		t.Fatal(err)
	}
	const end = `end:   "2027-02-15T00:00:00Z"`
	if strings.Count(string(data), end) != 1 {
		t.Fatalf("%q is not in hardware-minimal exactly once", end)
	}
	short := filepath.Join(t.TempDir(), "hardware-minimal.yaml")
	if err := os.WriteFile(short, []byte(strings.Replace(string(data), end, `end: "2027-01-07T00:00:00Z"`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if status, stdout, stderr := run("validate", short, "--hardware", "../../hardware"); status != 0 ||
		!strings.Contains(stdout, "valid: stages 1 to 7 passed") {
		t.Fatalf("with the catalogue: status = %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	status, stdout, _ := run("validate", minimal)
	if status != 1 || !strings.Contains(stdout, "[model_not_in_catalogue]") {
		t.Fatalf("without a catalogue: status = %d, stdout %q", status, stdout)
	}
	if status, _, stderr := run("validate", fewDays, "--hardware", fewDays); status != 2 || stderr == "" {
		t.Fatalf("a file as the catalogue: status = %d, stderr %q", status, stderr)
	}
	save := filepath.Join(t.TempDir(), "game.json")
	if status, _, stderr := run("author", "new", minimal, "--save", save, "--hardware", "../../hardware"); status != 0 {
		t.Fatalf("author new with the catalogue: status = %d, stderr %q", status, stderr)
	}
	if status, _, stderr := run("author", "advance", save, "1h"); status != 0 {
		t.Fatalf("author advance with no catalogue: status = %d, stderr %q", status, stderr)
	}
	if status, _, _ := run("author", "new", minimal, "--save", save); status != 1 {
		t.Fatalf("author new without a catalogue: status = %d, want 1", status)
	}
}
