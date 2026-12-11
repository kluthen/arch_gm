package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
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
	want := "engine 0.3.0\napi 1\n"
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
	if kinds := sch.Properties.Events.Items.Properties.Kind.Enum; !slices.Equal(kinds, []string{"catalogue_change", "crash", "marketing_push", "network_outage", "opportunity", "part_failure", "power_cut"}) {
		t.Fatalf("event kinds admitted: %v, want [catalogue_change crash marketing_push network_outage opportunity part_failure power_cut]", kinds)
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

// archgm catalog prints the committed game master's catalogue by default,
// and the committed player reference for --audience player.
//
// @test-link [[req_generated_references]]
// @test-link [[specification_generated_references_layout]]
func TestCatalogPrintsTheCommittedReferences(t *testing.T) {
	for _, tc := range []struct {
		args []string
		path string
	}{
		{nil, "../../.claude/skills/scenario-catalog/catalog.md"},
		{[]string{"--audience", "player", "--format", "md"}, "../../.claude/skills/player-cli/reference.md"},
	} {
		status, stdout, stderr := run(append([]string{"catalog"}, tc.args...)...)
		if status != 0 {
			t.Fatalf("catalog %v: status = %d (stderr %q)", tc.args, status, stderr)
		}
		committed, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		if stdout != string(committed) {
			t.Errorf("%s differs from archgm catalog %v: run make generate", tc.path, tc.args)
		}
	}
	if status, _, _ := run("catalog", "--audience", "author"); status != 2 {
		t.Errorf("an unknown audience: status = %d, want 2", status)
	}

	out := t.TempDir()
	if status, _, stderr := run("catalog", "--audience", "hardware", "--hardware", "../../hardware", "--out", out); status != 0 {
		t.Fatalf("catalog --audience hardware: status = %d (stderr %q)", status, stderr)
	}
	for _, name := range []string{"models.md", "kinds.md"} {
		got, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		committed, err := os.ReadFile(filepath.Join("../../.claude/skills/hardware-catalogue", name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, committed) {
			t.Errorf("hardware-catalogue/%s differs from archgm catalog --audience hardware: run make generate", name)
		}
	}
}

// The hardware references: models.md gives every model under its kind,
// in the registry's order, with its numbers, and a kind without a model
// says so; kinds.md gives every part kind's fields, units and ranges, the
// common fields its terms take and its own. JSON gives the same documents.
//
// @test-link [[req_generated_references]]
// @test-link [[req_hardware_catalogue]]
// @test-link [[user_story_game_master_adds_a_hardware_model]]
func TestCatalogHardwareWritesModelsAndKinds(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"hdd-4tb-nas.yaml", "isp-pro.yaml", "ups-1500va.yaml"} {
		data, err := os.ReadFile(filepath.Join("../../hardware", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := t.TempDir()
	if status, stdout, stderr := run("catalog", "--audience", "hardware", "--hardware", dir, "--out", out); status != 0 || stdout != "" {
		t.Fatalf("status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	models, kinds := read("models.md"), read("kinds.md")

	for _, line := range []string{
		"# Hardware models\n\nGenerated by `archgm catalog --audience hardware --format md` through `make generate`; never edit it by hand.\n",
		"\n## disk\n",
		"| `hdd-4tb-nas` | 4 TB NAS hard drive | 110.00 | 3d | 1825d | 4000 GB | hdd | 14 | 150 MB/s | 0d: 1.3, 2920d: 2.5, 3650d: 4.25 | 0d: 3, 365d: 6, 1095d: 9 |",
		"\n## psu\n\nNo model.\n",
		"| `isp-pro` | Pro internet line | 70.00 | 10d | Pro internet line | pro | {clock: business, hours: 9} | 0d: 1 | 0d: 2 |",
		"| `ups-1500va` | 1500 VA UPS | 450.00 | 5d | 1460d | 50m |",
		"- `hdd-4tb-nas`: The NAS-class drive: cheaper, URE class 14,",
	} {
		if !strings.Contains(models, line) {
			t.Errorf("models.md lacks %q:\n%s", line, models)
		}
	}
	if strings.Index(models, "## disk") > strings.Index(models, "## isp_line") ||
		strings.Index(models, "## isp_line") > strings.Index(models, "## ups") {
		t.Errorf("models.md's kinds are not in the registry's order:\n%s", models)
	}

	for _, line := range []string{
		"# Hardware part kinds\n\nGenerated by `archgm catalog --audience hardware --format md` through `make generate`; never edit it by hand.\n",
		"\n## disk\n",
		"| `capacity_gb` | integer | GB | 1 to 100000 |  | yes |",
		"| `failure.modern[].afr` | decimal | percent a year |",
		"\n## isp_line\n",
		"| `failure.harsh[].per_year` | decimal | outages a year | 0 to 52 |",
		"| `price` | money |  | at least 0 |  | yes | the price per month |",
		"\n## support_contract\n",
		"- **Installed:** not installed:",
	} {
		if !strings.Contains(kinds, line) {
			t.Errorf("kinds.md lacks %q:\n%s", line, kinds)
		}
	}
	support := kinds[strings.Index(kinds, "## support_contract"):]
	if strings.Contains(support, "`life`") || strings.Contains(support, "`failure`") {
		t.Errorf("a support contract takes no life and no curve:\n%s", support)
	}

	jsonOut := t.TempDir()
	if status, _, stderr := run("catalog", "--audience", "hardware", "--hardware", dir, "--out", jsonOut, "--format", "json"); status != 0 {
		t.Fatalf("json: status %d, stderr %q", status, stderr)
	}
	var doc struct {
		Kinds []struct {
			Kind   string `json:"kind"`
			Models []struct {
				ID    string `json:"id"`
				Price string `json:"price"`
			} `json:"models"`
		} `json:"kinds"`
	}
	data, err := os.ReadFile(filepath.Join(jsonOut, "models.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Kinds) == 0 || doc.Kinds[0].Kind != "disk" || len(doc.Kinds[0].Models) != 1 || doc.Kinds[0].Models[0].Price != "110.00" {
		t.Errorf("models.json %+v", doc)
	}
	if _, err := os.Stat(filepath.Join(jsonOut, "kinds.json")); err != nil {
		t.Error(err)
	}
}

// The hardware-catalogue skill's template is a valid model as it stands,
// its id its file's name, so a copy starts from a model the check passes.
//
// @test-link [[user_story_game_master_adds_a_hardware_model]]
func TestHardwareCatalogueTemplateValidates(t *testing.T) {
	status, stdout, stderr := run("hardware", "check", "--hardware", "../../.claude/skills/hardware-catalogue", "--scenarios", t.TempDir())
	if status != 0 || !strings.Contains(stdout, "1 models, every file valid") {
		t.Errorf("template.yaml: status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
}

// The scenario-writing skill's YAML files pass archgm validate as they
// stand, so the game master starts from a scenario the validator passes.
//
// @test-link [[user_story_game_master_writes_a_scenario]]
func TestScenarioWritingFilesValidate(t *testing.T) {
	for _, name := range []string{"template.yaml", "example-v03.yaml", "example-v04.yaml"} {
		status, stdout, stderr := run("validate", filepath.Join("../../.claude/skills/scenario-writing", name), "--hardware", "../../hardware")
		if status != 0 || !strings.Contains(stdout, "valid: stages 1 to 7 passed") {
			t.Errorf("%s: status %d, stdout %q, stderr %q", name, status, stdout, stderr)
		}
	}
}

// The hardware references are written from a valid catalogue only: an
// invalid model file is reported and nothing is written; the audience
// needs --out, which the other audiences refuse.
//
// @test-link [[req_hardware_catalogue]]
func TestCatalogHardwareRefusesAnInvalidCatalogue(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.yaml"), []byte("id: bad\nkind: floppy\nlabel: x\nprice: \"1.00\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	status, _, stderr := run("catalog", "--audience", "hardware", "--hardware", dir, "--out", out)
	if status != 1 || !strings.Contains(stderr, "bad.yaml") {
		t.Errorf("an invalid model: status %d, stderr %q", status, stderr)
	}
	if entries, _ := os.ReadDir(out); len(entries) != 0 {
		t.Errorf("an invalid catalogue wrote %v", entries)
	}
	if status, _, _ := run("catalog", "--audience", "hardware", "--hardware", dir); status != 2 {
		t.Errorf("no --out: status %d, want 2", status)
	}
	if status, _, _ := run("catalog", "--audience", "hardware", "--hardware", filepath.Join(dir, "none"), "--out", out); status != 2 {
		t.Errorf("no catalogue directory: status %d, want 2", status)
	}
	if status, _, _ := run("catalog", "--audience", "gm", "--out", out); status != 2 {
		t.Errorf("--out with the gm audience: status %d, want 2", status)
	}
}

// The player reference has its sections in order, the same in Markdown and
// JSON, teaches the alert on no data, and names no event kind, trait model,
// author or headless command, or scenario.
//
// @test-link [[rule_player_reference_names_no_scenario]]
// @test-link [[specification_generated_references_layout]]
func TestPlayerReferenceSectionsAndWhatItLeavesOut(t *testing.T) {
	_, md, _ := run("catalog", "--audience", "player")
	_, js, _ := run("catalog", "--audience", "player", "--format", "json")
	var doc struct {
		Sections []struct{ Title string } `json:"sections"`
	}
	if err := json.Unmarshal([]byte(js), &doc); err != nil {
		t.Fatal(err)
	}
	want := []string{"Commands", "Actions", "Observables", "Alert rules", "The wait", "Notices", "The player's advice"}
	var mdTitles, jsTitles []string
	for _, line := range strings.Split(md, "\n") {
		if t, ok := strings.CutPrefix(line, "## "); ok {
			mdTitles = append(mdTitles, t)
		}
	}
	for _, s := range doc.Sections {
		jsTitles = append(jsTitles, s.Title)
	}
	if strings.Join(mdTitles, "|") != strings.Join(want, "|") || strings.Join(jsTitles, "|") != strings.Join(want, "|") {
		t.Fatalf("sections: md %q, json %q, want %q", mdTitles, jsTitles, want)
	}
	_, advice, _ := strings.Cut(md, "## The player's advice")
	if !strings.Contains(advice, "no data for every box") || !strings.Contains(advice, "=nodata") || !strings.Contains(advice, "lagging indicator") {
		t.Errorf("the advice does not teach the alert on no data and the lagging indicator:\n%s", advice)
	}

	words := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(md), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '-')
	}) {
		words[w] = true
	}
	s := registries()
	var banned []string
	banned = append(banned, s.EventKinds.Names()...)
	banned = append(banned, s.TraitModels.Names()...)
	for _, dir := range []string{"../../scenarios", "../../testdata/scenarios/valid"} {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if e.IsDir() {
				banned = append(banned, e.Name())
			}
		}
	}
	for _, name := range banned {
		// The signals model none is the everyday word, which the
		// reference uses as such.
		if words[name] && name != "none" {
			t.Errorf("the player reference names %q", name)
		}
	}
	_, body, _ := strings.Cut(md, "## Commands") // past the generated line, which names catalog
	for _, c := range commands {
		if c.class != classPlayer && strings.Contains(body, "archgm "+c.fullName()) {
			t.Errorf("the player reference names archgm %s", c.fullName())
		}
	}
}

// The player reference names every player observable of a game with
// segments, signals and contracts (each box's and segment's under
// <box>. and <segment>.), under Observables and as an alert condition's
// form, every action and notice kind, and the wait's offer reason.
//
// @test-link [[req_generated_references]]
// @test-link [[specification_generated_references_layout]]
func TestPlayerReferenceNamesEveryPlayerEntry(t *testing.T) {
	_, md, _ := run("catalog", "--audience", "player")
	section := func(title string) string {
		_, rest, ok := strings.Cut(md, "\n## "+title+"\n")
		if !ok {
			t.Fatalf("no section %q", title)
		}
		body, _, _ := strings.Cut(rest, "\n## ")
		return body
	}

	set := registries()
	sc, err := scenario.LoadFile(set, nil, "../../testdata/scenarios/ui/ui-segments/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	g, err := sim.New(sc, set, sim.Options{})
	if err != nil {
		t.Fatal(err)
	}
	prefixes := map[string]string{}
	for _, b := range sc.Architecture.Boxes {
		prefixes[b.ID] = "<box>"
	}
	for _, s := range sc.Customers.Segments {
		prefixes[s.ID] = "<segment>"
	}
	observables, alerts := section("Observables"), section("Alert rules")
	seen := map[string]bool{}
	for _, o := range g.Observables() {
		if o.Grant == "" {
			continue
		}
		name := o.Name
		if owner, rest, ok := strings.Cut(name, "."); ok && prefixes[owner] != "" {
			name = prefixes[owner] + "." + rest
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		if !strings.Contains(observables, "`"+name+"`") {
			t.Errorf("Observables does not name `%s`", name)
		}
		if !strings.Contains(alerts, "`"+name+"`") {
			t.Errorf("Alert rules gives no condition form on `%s`", name)
		}
	}
	for _, want := range []string{"<segment>.tickets", "social", "<segment>.mrr"} {
		if !seen[want] {
			t.Errorf("the fixture grants no %s: pick one that does", want)
		}
	}

	for _, names := range []struct {
		section string
		names   []string
	}{{"Actions", set.Actions.Names()}, {"Notices", set.NoticeKinds.Names()}} {
		body := section(names.section)
		for _, n := range names.names {
			if !strings.Contains(body, "- `"+n+"`") {
				t.Errorf("%s does not list `%s`", names.section, n)
			}
		}
	}
	if !strings.Contains(section("Commands"), "block until an alert, an offer,") {
		t.Errorf("the wait's summary does not name the offer reason")
	}
}

// Under ARCHGM_PLAYER_ONLY=1 catalog is refused at either audience: the
// playtester reads the generated reference through its skill.
//
// @test-link [[rule_player_only_mode]]
// @test-link [[specification_command_classes]]
func TestPlayerOnlyRefusesCatalogAtEitherAudience(t *testing.T) {
	t.Setenv(PlayerOnlyEnv, "1")
	for _, audience := range []string{"gm", "player", "hardware"} {
		status, stdout, stderr := run("catalog", "--audience", audience)
		if status != 1 || stdout != "" || !strings.Contains(stderr, "forbidden_for_player") {
			t.Errorf("catalog --audience %s: status %d, stdout %q, stderr %q", audience, status, stdout, stderr)
		}
	}
}
