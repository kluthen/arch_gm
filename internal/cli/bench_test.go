package cli

import (
	"regexp"
	"strings"
	"testing"
)

const (
	firstServer  = "../../testdata/scenarios/valid/first-server/scenario.yaml"
	v03Reference = "../../testdata/scenarios/valid/v03-reference/scenario.yaml"
)

// archgm bench on a day of the §10.4 example reports the machine, the
// overall cost per tick and ticks per second, and the cost of every layer
// the hook reports.
//
// @test-link [[req_performance_budget]]
// @test-link [[req_headless_tools]]
func TestBenchReportsOverallAndPerLayerCost(t *testing.T) {
	status, stdout, stderr := run("bench", "--days", "1", firstServer)
	if status != 0 {
		t.Fatalf("status = %d, want 0 (stderr %q)", status, stderr)
	}
	for _, want := range []*regexp.Regexp{
		regexp.MustCompile(`(?m)^scenario  first-server, 86400 ticks of 3628800 \(2027-01-04 00:00 UTC to 2027-01-05 00:00 UTC\)$`),
		regexp.MustCompile(`(?m)^machine   .+, \d+ threads, host .+$`),
		regexp.MustCompile(`(?m)^go        go\S+ linux/amd64 GOAMD64=\S+$`),
		regexp.MustCompile(`(?m)^overall   \d+\.\d ns/tick, \d+ ticks/s, \d+\.\d{3} s$`),
		regexp.MustCompile(`(?m)^  queue +86400 +\d+\.\d +\d+\.\d$`),
		regexp.MustCompile(`(?m)^  flow +86400 +\d+\.\d +\d+\.\d$`),
		regexp.MustCompile(`(?m)^  minute +1440 +\d+\.\d +\d+\.\d$`),
		regexp.MustCompile(`(?m)^  checks +86400 +\d+\.\d +\d+\.\d$`),
		regexp.MustCompile(`(?m)^  day +1 +\d+\.\d +\d+\.\d$`),
		regexp.MustCompile(`(?m)^  outside +-?\d+\.\d$`),
		regexp.MustCompile(`(?m)^  total +\d+\.\d$`),
	} {
		if !want.MatchString(stdout) {
			t.Errorf("no line matches %s in:\n%s", want, stdout)
		}
	}
}

// archgm bench runs the v0.3 reference scenario too (v0.3 MS §15.3): a day
// of it reports its overall cost per tick and each layer's.
//
// @test-link [[req_performance_budget_customers_in_depth]]
func TestBenchRunsTheV03Reference(t *testing.T) {
	status, stdout, stderr := run("bench", "--days", "1", v03Reference)
	if status != 0 {
		t.Fatalf("status = %d, want 0 (stderr %q)", status, stderr)
	}
	for _, want := range []*regexp.Regexp{
		regexp.MustCompile(`(?m)^scenario  v03-reference, 86400 ticks of 4838400 \(2027-01-04 00:00 UTC to 2027-01-05 00:00 UTC\)$`),
		regexp.MustCompile(`(?m)^overall   \d+\.\d ns/tick, \d+ ticks/s, \d+\.\d{3} s$`),
		regexp.MustCompile(`(?m)^  flow +86400 +\d+\.\d +\d+\.\d$`),
		regexp.MustCompile(`(?m)^  minute +1440 +\d+\.\d +\d+\.\d$`),
	} {
		if !want.MatchString(stdout) {
			t.Errorf("no line matches %s in:\n%s", want, stdout)
		}
	}
}

// --days counts whole days from the start and stops at the scenario's end;
// without it the whole scenario runs.
//
// @test-link [[req_headless_tools]]
func TestBenchDaysIsCappedAtTheEnd(t *testing.T) {
	const end = 42 * 86400
	for _, tc := range []struct{ days, want int64 }{{0, end}, {1, 86400}, {41, 41 * 86400}, {42, end}, {100, end}} {
		if got := benchTicks(tc.days, end); got != tc.want {
			t.Errorf("benchTicks(%d, %d) = %d, want %d", tc.days, end, got, tc.want)
		}
	}
}

// @test-link [[module_cli_commands]]
func TestBenchRefusesBadArguments(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		status int
		stderr string
	}{
		{[]string{"bench"}, 2, "usage: archgm bench <scenario.yaml> [--days <n>]"},
		{[]string{"bench", firstServer, firstServer}, 2, "usage: archgm bench"},
		{[]string{"bench", firstServer, "--days", "0"}, 2, "--days must be at least 1, not 0"},
		{[]string{"bench", firstServer, "--days", "x"}, 2, `invalid value "x" for flag -days`},
		{[]string{"bench", "no-such-file.yaml"}, 2, "no-such-file.yaml: open no-such-file.yaml"},
		{[]string{"bench", "../../testdata/scenarios/invalid/missing-field.yaml"}, 1, "missing-field.yaml: "},
	} {
		status, stdout, stderr := run(tc.args...)
		if status != tc.status || stdout != "" || !strings.Contains(stderr, tc.stderr) {
			t.Errorf("%v: status = %d, stdout %q, stderr %q; want %d, nothing, and %q", tc.args, status, stdout, stderr, tc.status, tc.stderr)
		}
	}
}

// archgm bench reads a scenario's models from the hardware catalogue given
// by --hardware: a day of hardware-minimal runs.
//
// @test-link [[req_headless_tools]]
// @test-link [[specification_hardware_directory]]
func TestBenchRunsAHardwareScenario(t *testing.T) {
	const hardwareMinimal = "../../testdata/scenarios/valid/hardware-minimal/scenario.yaml"
	status, stdout, stderr := run("bench", "--days", "1", "--hardware", "../../hardware", hardwareMinimal)
	if status != 0 {
		t.Fatalf("status = %d, want 0 (stderr %q)", status, stderr)
	}
	if want := regexp.MustCompile(`(?m)^scenario  hardware-minimal, 86400 ticks of \d+ `); !want.MatchString(stdout) {
		t.Errorf("no line matches %s in:\n%s", want, stdout)
	}
	if status, _, _ := run("bench", "--days", "1", "--hardware", t.TempDir(), hardwareMinimal); status != exitRejected {
		t.Errorf("without the catalogue: status = %d, want %d", status, exitRejected)
	}
}
