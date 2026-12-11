package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// archgm hardware check: every file of the committed catalogue is valid,
// and each model is listed with the scenarios using it, each a committed
// scenario's folder, or "no scenario".
//
// @test-link [[module_hardware_catalogue]]
// @test-link [[req_starting_hardware_catalogue]]
// @test-link [[rule_published_model_never_changes_meaning]]
func TestHardwareCheckCommittedCatalogue(t *testing.T) {
	status, stdout, stderr := run("hardware", "check", "--hardware", "../../hardware", "--scenarios", "../../scenarios")
	if status != 0 || stderr != "" {
		t.Fatalf("status = %d, stderr %q, stdout:\n%s", status, stderr, stdout)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if lines[0] != "../../hardware: 10 models, every file valid" || len(lines) != 11 {
		t.Fatalf("stdout:\n%s", stdout)
	}
	for _, l := range lines[1:] {
		fields := strings.Fields(l)
		if len(fields) < 3 {
			t.Errorf("%q: want a model, its kind and its users", l)
			continue
		}
		users := strings.Join(fields[2:], " ")
		if users == "no scenario" {
			continue
		}
		for _, id := range strings.Split(users, ", ") {
			if _, err := os.Stat(filepath.Join("../../scenarios", id, "scenario.yaml")); err != nil {
				t.Errorf("%q: %s is not a committed scenario: %v", l, id, err)
			}
		}
	}
}

// The check lists, for each model, the scenarios that name it with use, read
// through the node tree alone; an invalid file is reported and fails the
// check; a scenario the reader refuses is skipped with a note.
//
// @test-link [[rule_published_model_never_changes_meaning]]
// @test-link [[module_hardware_catalogue]]
func TestHardwareCheckListsUsersAndFaults(t *testing.T) {
	hw, root := t.TempDir(), t.TempDir()
	for _, id := range []string{"psu-550w", "switch-8p"} {
		data, err := os.ReadFile(filepath.Join("../../hardware", id+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(hw, id+".yaml"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	scenarios := map[string]string{
		"b-office": "hardware:\n  models:\n    - {use: psu-550w}\n    - {use: switch-8p, price: \"50.00\"}\n",
		"a-shop":   "hardware:\n  models:\n    - {use: psu-550w}\n    - {id: own-disk, kind: disk}\n",
		"c-cloud":  "meta: {id: c-cloud}\n",
		"d-broken": "a: &x 1\n",
	}
	for id, text := range scenarios {
		if err := os.MkdirAll(filepath.Join(root, id), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, id, "scenario.yaml"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	status, stdout, stderr := run("hardware", "check", "--hardware", hw, "--scenarios", root)
	if status != 0 {
		t.Fatalf("status = %d, stderr %q", status, stderr)
	}
	if !strings.Contains(stdout, "psu-550w   psu     a-shop, b-office\n") || !strings.Contains(stdout, "switch-8p  switch  b-office\n") {
		t.Errorf("stdout:\n%s", stdout)
	}
	if !strings.Contains(stderr, "d-broken") || !strings.Contains(stderr, "skipped") {
		t.Errorf("stderr %q, want d-broken skipped", stderr)
	}

	if err := os.WriteFile(filepath.Join(hw, "bad.yaml"), []byte("id: bad\nkind: raid_controller\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	status, stdout, _ = run("hardware", "check", "--hardware", hw, "--scenarios", root)
	if status != 1 || !strings.Contains(stdout, `bad.yaml: line 2: kind: unknown part kind "raid_controller"`) ||
		!strings.Contains(stdout, "2 models valid, invalid files: 1") {
		t.Errorf("status = %d, stdout:\n%s", status, stdout)
	}

	for _, args := range [][]string{
		{"hardware", "check", "extra"},
		{"hardware", "check", "--nope"},
		{"hardware", "check", "--hardware", filepath.Join(hw, "missing"), "--scenarios", root},
		{"hardware", "check", "--hardware", hw, "--scenarios", filepath.Join(root, "missing")},
	} {
		if status, _, stderr := run(args...); status != 2 || stderr == "" {
			t.Errorf("%v: status = %d, stderr %q; want 2 and a message", args, status, stderr)
		}
	}
}
