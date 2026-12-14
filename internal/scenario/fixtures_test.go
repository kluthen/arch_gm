package scenario

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
)

// fixture is the finding an invalid fixture is refused with.
type fixture struct {
	stage int
	code  string
	line  int
	path  string
}

// invalidFixtures lists every file under testdata/scenarios/invalid with its
// expected findings, at least one rule of stages 1 to 3 per fixture and a
// fixture per rule. The file too large to commit is made by the test.
var invalidFixtures = map[string][]fixture{
	// Stage 1: the reader's refusals, codes unchanged, then the format.
	"syntax-error.yaml":            {{1, CodeSyntax, 7, ""}},
	"empty-file.yaml":              {{1, CodeEmpty, 1, ""}},
	"yaml-anchor.yaml":             {{1, CodeAnchor, 7, "events[0].timing"}},
	"yaml-alias.yaml":              {{1, CodeAnchor, 7, "events[0].timing"}, {1, CodeAlias, 10, "events[1].timing"}},
	"yaml-merge-key.yaml":          {{1, CodeMergeKey, 9, `events[0].timing.window["<<"]`}},
	"yaml-explicit-tag.yaml":       {{1, CodeExplicitTag, 13, "events[1].timing.window.to"}},
	"yaml-duplicate-key.yaml":      {{1, CodeDuplicateKey, 9, "events[0].target"}},
	"yaml-multiple-documents.yaml": {{1, CodeMultipleDocuments, 4, ""}},
	"yaml-too-deep-block.yaml":     {{1, CodeTooDeep, 34, "a1.a2.a3.a4.a5.a6.a7.a8.a9.a10.a11.a12.a13.a14.a15.a16.a17.a18.a19.a20.a21.a22.a23.a24.a25.a26.a27.a28.a29.a30.a31.a32"}},
	"yaml-too-deep-flow.yaml":      {{1, CodeTooDeep, 2, "deep" + strings.Repeat("[0]", 31)}},
	"yaml-too-deep-mixed.yaml":     {{1, CodeTooDeep, 18, "a1.a2.a3.a4.a5.a6.a7.a8.a9.a10.a11.a12.a13.a14.a15.a16.flow" + strings.Repeat("[0]", 15)}},
	"too-many-refusals.yaml":       nil, // checked below
	"unknown-format.yaml":          {{1, CodeUnknownFormat, 2, "format"}},
	"unsupported-version.yaml":     {{1, CodeUnsupportedVersion, 3, "version"}},
	"json-syntax.json":             {{1, CodeJSONSyntax, 1, ""}},
	"json-trailing-data.json":      {{1, CodeJSONTrailingData, 2, ""}},
	"json-duplicate-key.json":      {{1, CodeJSONDuplicateKey, 1, "seed"}},

	// Stage 2.
	"unknown-field.yaml":           {{2, CodeUnknownField, 35, "customers.segments[0].region"}},
	"missing-field.yaml":           {{2, CodeMissingField, 2, "title"}},
	"wrong-type.yaml":              {{2, CodeWrongType, 6, "seed"}},
	"bad-value.yaml":               {{2, CodeBadValue, 62, "events[0].id"}},
	"out-of-range.yaml":            {{2, CodeOutOfRange, 19, "catalogue.sizes[1].vcpu"}},
	"unknown-value.yaml":           {{2, CodeUnknownValue, 73, "events[1].expect"}},
	"unknown-kind.yaml":            {{2, CodeUnknownKind, 63, "events[0].kind"}},
	"unknown-model.yaml":           {{2, CodeUnknownModel, 44, "customers.segments[0].churn.model"}},
	"unknown-timing.yaml":          {{2, CodeUnknownTiming, 65, "events[0].timing.every"}},
	"unknown-action.yaml":          {{2, CodeUnknownAction, 54, "availability.actions[1]"}},
	"not-whole-minute.yaml":        {{2, CodeNotWholeMin, 7, "start"}},
	"too-many-journeys.yaml":       {{3, CodeLimitExceeded, 67, "customers.segments[0].journey.journeys[12]"}},
	"size-field-not-for-kind.yaml": {{2, CodeBadValue, 21, "catalogue.sizes[3].vcpu"}},
	"data-not-on-database.yaml":    {{2, CodeBadValue, 24, "architecture.boxes[0].data"}},

	// Stage 3.
	"reserved-id.yaml":                                   {{3, CodeReservedID, 51, "economy.recurring_expenses[0].id"}},
	"duplicate-id.yaml":                                  {{3, CodeDuplicateID, 32, "customers.segments[0].id"}},
	"unknown-reference-box-size.yaml":                    {{3, CodeUnknownReference, 24, "architecture.boxes[0].size"}},
	"carry-to-not-a-site.yaml":                           {{3, CodeUnknownReference, 75, "policies[3].carry_to"}},
	"unknown-reference-line-end.yaml":                    {{3, CodeUnknownReference, 28, "architecture.lines[1].to"}},
	"unknown-reference-journey-step.yaml":                {{3, CodeUnknownReference, 42, "customers.segments[0].journey.steps[1].box"}},
	"unknown-reference-event-target.yaml":                {{3, CodeUnknownReference, 70, "events[1].target"}},
	"unknown-reference-availability-box.yaml":            {{3, CodeUnknownReference, 55, "availability.sizes.cache"}},
	"unknown-reference-availability-size.yaml":           {{3, CodeUnknownReference, 55, "availability.sizes.db[1]"}},
	"size-for-mismatch-box.yaml":                         {{3, CodeSizeForMismatch, 25, "architecture.boxes[1].size"}},
	"size-for-mismatch-availability.yaml":                {{3, CodeSizeForMismatch, 55, "availability.sizes.db[1]"}},
	"end-not-after-start.yaml":                           {{3, CodeEndNotAfterStart, 8, "end"}},
	"span-too-long.yaml":                                 {{3, CodeSpanTooLong, 8, "end"}},
	"instant-outside-game.yaml":                          {{3, CodeInstantOutside, 65, "events[0].timing.at"}},
	"window-reversed.yaml":                               {{3, CodeWindowReversed, 71, "events[1].timing.window"}},
	"timeout-too-short.yaml":                             {{3, CodeTimeoutTooShort, 41, "customers.segments[0].journey.timeout"}},
	"rise-time-below-fall-time.yaml":                     {{3, CodeRiseBelowFall, 43, "customers.segments[0].satisfaction.rise_time"}},
	"currency-not-two-decimals.yaml":                     {{3, CodeCurrency, 9, "currency"}},
	"size-not-available.yaml":                            {{3, CodeSizeNotAvailable, 24, "architecture.boxes[0].size"}},
	"no-objective.yaml":                                  {{3, CodeNoObjective, 57, "objectives"}},
	"tree-start-not-allowed.yaml":                        {{3, CodeTreeStart, 43, "customers.segments[0].journey.steps[0].box"}},
	"call-without-line-segment.yaml":                     {{3, CodeCallNoLine, 56, "customers.segments[1].journey.steps[0].box"}},
	"duplicate-step-id.yaml":                             {{3, CodeDuplicateStepID, 42, "customers.segments[0].journey.steps[2].box"}},
	"from-unknown.yaml":                                  {{3, CodeFromUnknown, 42, "customers.segments[0].journey.steps[1].from"}},
	"from-not-earlier.yaml":                              {{3, CodeFromNotEarlier, 42, "customers.segments[0].journey.steps[0].from"}},
	"call-from-leaf.yaml":                                {{3, CodeCallFromLeaf, 42, "customers.segments[0].journey.steps[2].box"}},
	"self-call.yaml":                                     {{3, CodeSelfCall, 42, "customers.segments[0].journey.steps[1].box"}},
	"cost-not-for-kind.yaml":                             {{3, CodeCostNotForKind, 42, "customers.segments[0].journey.steps[0].io_ops"}},
	"cost-required.yaml":                                 {{3, CodeCostRequired, 42, "customers.segments[0].journey.steps[0].cpu_ms"}},
	"cost-required-io-ops.yaml":                          {{3, CodeCostRequired, 45, "customers.segments[0].journey.steps[2].io_ops"}},
	"cost-not-for-kind-writes.yaml":                      {{3, CodeCostNotForKind, 38, "architecture.workloads[0].steps[1].writes_kb"}},
	"writes-without-data.yaml":                           {{3, CodeWritesWithout, 45, "customers.segments[0].journey.steps[1].writes_kb"}},
	"requires-cycle.yaml":                                {{3, CodeRequiresCycle, 43, "customers.segments[0].journey.journeys[0].requires"}, {3, CodeRequiresCycle, 45, "customers.segments[0].journey.journeys[1].requires"}},
	"requires-across-segments.yaml":                      {{3, CodeRequiresAcross, 62, "customers.segments[1].journey.journeys[0].requires"}},
	"duplicate-id-data.yaml":                             {{3, CodeDuplicateID, 26, "architecture.boxes[2].data.id"}},
	"unknown-reference-workload-source.yaml":             {{3, CodeUnknownReference, 30, "architecture.workloads[0].source"}},
	"limit-exceeded-steps.yaml":                          {{3, CodeLimitExceeded, 42, "customers.segments[0].journey.steps[16]"}},
	"no-active-segment.yaml":                             {{3, CodeNoActiveSegment, 32, "customers.segments"}},
	"duplicate-journey-id.yaml":                          {{3, CodeDuplicateID, 45, "customers.segments[0].journey.journeys[1].id"}},
	"timeout-too-short-journey-mix.yaml":                 {{3, CodeTimeoutTooShort, 46, "customers.segments[0].journey.journeys[1].timeout"}},
	"unknown-reference-journey-mix-step.yaml":            {{3, CodeUnknownReference, 46, "customers.segments[0].journey.journeys[1].steps[1].box"}},
	"limit-exceeded-events.yaml":                         {{3, CodeLimitExceeded, 62, "events"}},
	"limit-exceeded-objectives.yaml":                     {{3, CodeLimitExceeded, 58, "objectives"}},
	"id-not-folder-name/scenario.yaml":                   {{3, CodeIDNotFolderName, 4, "id"}},
	"base-mem-above-ram.yaml":                            {{3, CodeBaseMemAboveRAM, 24, "architecture.boxes[0].params.base_mem_mb"}},
	"recover-after-missing.yaml":                         {{3, CodeRecoverAfter, 66, "events[0].params.recover_after"}},
	"market-size-below-initial-customers.yaml":           {{3, CodeMarketSize, 45, "customers.segments[0].acquisition.market_size"}},
	"target-required.yaml":                               {{3, CodeTargetRequired, 68, "events[1]"}},
	"window-reversed-background.yaml":                    {{3, CodeWindowReversed, 71, "events[1].timing.background"}},
	"limit-exceeded-background.yaml":                     {{3, CodeLimitExceeded, 62, "events"}},
	"signal-delay-not-whole-minute.yaml":                 {{3, CodeNotWholeMin, 46, "customers.segments[0].signals.ticket_delay"}},
	"duplicate-account-id.yaml":                          {{3, CodeDuplicateID, 39, "customers.segments[0].accounts[1].id"}},
	"account-not-in-term-started.yaml":                   {{3, CodeAccountNotInTerm, 40, "customers.segments[0].accounts[1].started"}},
	"account-not-in-term-renewal.yaml":                   {{3, CodeAccountNotInTerm, 40, "customers.segments[0].accounts[1].started"}},
	"refund-share-on-contract.yaml":                      {{3, CodeRefundOnContract, 45, "customers.segments[0].signals.refund_share"}},
	"ahead-with-announce-ahead-only.yaml":                {{3, CodeAheadOnly, 66, "events[0].params.ahead"}},
	"announce-ahead-with-when.yaml":                      {{3, CodeAheadWithWhen, 66, "events[0].params.announce"}},
	"min-apdex-not-below-adequacy.yaml":                  {{3, CodeMinApdex, 66, "events[0].params.min_apdex"}},
	"push-target-inactive.yaml":                          {{3, CodePushInactive, 80, "events[0].target"}},
	"push-target-not-self-serve.yaml":                    {{3, CodePushTargetKind, 63, "events[0].target"}},
	"on-with-during.yaml":                                {{3, CodeOnWithDuring, 60, "objectives[1].params.during"}},
	"mode-not-for-kind-survive.yaml":                     {{3, CodeModeNotForKind, 58, "objectives[0].params.on"}},
	"window-reversed-objective.yaml":                     {{3, CodeWindowReversed, 59, "objectives[1].params.during"}},
	"unknown-reference-objective-segment.yaml":           {{3, CodeUnknownReference, 59, "objectives[1].params.segment"}},
	"renewal-outside-game.yaml":                          {{3, CodeRenewalOutside, 58, "objectives[1].params.account"}},
	"mode-not-for-kind-account-renews.yaml":              {{3, CodeModeNotForKind, 59, "objectives[1].params.during"}},
	"offer-answers-not-available.yaml":                   {{3, CodeOfferAnswers, 54, "availability.actions"}},
	"started-on-inactive-segment.yaml":                   {{3, CodeStartedInactive, 54, "customers.segments[1].accounts[0].started"}},
	"missing-started.yaml":                               {{3, CodeMissingField, 52, "customers.segments[1].accounts[0].started"}},
	"activate-segment-not-inactive.yaml":                 {{3, CodeActivateNotInactive, 85, "events[0].params.effects[0].segment"}},
	"segment-activated-twice.yaml":                       {{3, CodeActivatedTwice, 94, "events[1].params.effects[0].segment"}},
	"add-account-segment-not-active.yaml":                {{3, CodeAddAccountSegment, 83, "events[0].params.effects[0].segment"}},
	"add-account-in-background-offer.yaml":               {{3, CodeAddAccountBackground, 81, "events[0].params.effects[0]"}},
	"add-expense-in-background-offer.yaml":               {{3, CodeAddExpenseBackground, 81, "events[0].params.effects[0]"}},
	"target-refused.yaml":                                {{3, CodeTargetRefused, 76, "events[2].target"}},
	"expect-not-for-kind.yaml":                           {{3, CodeExpectNotForKind, 73, "events[1].expect"}},
	"unknown-reference-added-objective-account.yaml":     {{3, CodeUnknownReference, 81, "events[0].params.effects[0].objective.params.account"}},
	"unknown-reference-added-objective-other-offer.yaml": {{3, CodeUnknownReference, 94, "events[1].params.effects[0].objective.params.account"}},
	"duplicate-id-offer-expense.yaml":                    {{3, CodeDuplicateID, 82, "events[0].params.effects[0].expense.id"}},
	"push-objective-timing/scenario.yaml":                {{3, CodePushObjective, 61, "objectives[2].params.push"}},

	// Stage 3's hardware checks (MS v0.4 §14), against the game's catalogue.
	"model-not-in-catalogue.yaml":       {{3, CodeModelNotInCatalogue, 25, "hardware.models[2].use"}},
	"invalid-model.yaml":                {{3, CodeInvalidModel, 24, "hardware.models[1].lead_time"}},
	"preset-not-covered.yaml":           {{3, CodePresetNotCovered, 25, "hardware.models[1]"}},
	"duplicate-model-id.yaml":           {{3, CodeDuplicateID, 27, "hardware.models[4].use"}},
	"limit-exceeded-models.yaml":        {{3, CodeLimitExceeded, 23, "hardware.models"}},
	"limit-exceeded-sites.yaml":         {{3, CodeLimitExceeded, 28, "hardware.sites"}},
	"limit-exceeded-site-parts.yaml":    {{3, CodeLimitExceeded, 34, "hardware.sites[0].parts"}},
	"reserved-id-site.yaml":             {{3, CodeReservedID, 28, "hardware.sites[0].id"}},
	"unknown-reference-player-at.yaml":  {{3, CodeUnknownReference, 22, "hardware.player_at"}},
	"unknown-reference-box-site.yaml":   {{3, CodeUnknownReference, 43, "architecture.boxes[0].site"}},
	"unknown-reference-part-model.yaml": {{3, CodeUnknownReference, 49, "architecture.boxes[0].hardware.array.disks[1].model"}},
	"duplicate-part-id.yaml":            {{3, CodeDuplicateID, 49, "architecture.boxes[0].hardware.array.disks[1].id"}},
	"duplicate-id-site.yaml":            {{3, CodeDuplicateID, 28, "hardware.sites[0].id"}},
	"part-kind-misplaced.yaml":          {{3, CodePartMisplaced, 50, "architecture.boxes[0].hardware.psus[0].model"}},
	"array-disks-for-level.yaml":        {{3, CodeArrayDisks, 48, "architecture.boxes[0].hardware.array.disks"}},
	// A ninth removable disk in a box (spec D495).
	"out-of-range-removable-disks.yaml":        {{2, CodeOutOfRange, 52, "architecture.boxes[0].hardware.removable_disks"}},
	"installed-after-start.yaml":               {{3, CodeInstalledAfterStart, 34, "hardware.sites[0].parts[0].installed"}},
	"network-gear-on-shared-site.yaml":         {{3, CodeNetworkGearShared, 33, "hardware.sites[0].spares.switch-8p"}},
	"site-box-resized.yaml":                    {{3, CodeSiteBoxResized, 80, "availability.sizes.app[1]"}},
	"site-without-line.yaml":                   {{3, CodeSiteWithoutLine, 28, "hardware.sites[0]"}},
	"not-hardware-sensor.yaml":                 {{3, CodeNotHardwareSensor, 36, "hardware.sites[0].sensors[0]"}},
	"sensor-given-twice.yaml":                  {{3, CodeSensorTwice, 36, "hardware.sites[0].sensors[1]"}},
	"unknown-reference-event-target-part.yaml": {{3, CodeUnknownReference, 87, "events[0].target"}},
	"catalogue-change-sets-nothing.yaml":       {{3, CodeMissingField, 88, "events[0].params"}},
	"unknown-reference-event-target-site.yaml": {{3, CodeUnknownReference, 87, "events[0].target"}},
	"window-reversed-duration.yaml":            {{3, CodeWindowReversed, 96, "events[1].params.duration"}},
}

func checkFindings(t *testing.T, got Findings, want []fixture) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d findings, want %d:\n%v", len(got), len(want), got)
	}
	for i, w := range want {
		g := got[i]
		if g.Stage != w.stage || g.Code != w.code || g.Line != w.line || g.Path != w.path {
			t.Errorf("finding %d: stage %d, %s, line %d, path %q; want stage %d, %s, line %d, path %q (%s)",
				i, g.Stage, g.Code, g.Line, g.Path, w.stage, w.code, w.line, w.path, g.Message)
		}
		if g.Message == "" {
			t.Errorf("finding %d has no message", i)
		}
	}
}

// validatorFixtures are the invalid fixtures the loader accepts and the
// validator refuses at stage 3, once it has built the game: a conditional
// event naming an observable the game lacks (package validate's tests).
var validatorFixtures = map[string]bool{"conditional-nas-cpu.yaml": true}

// Every rule of validator stages 1 to 3 has an invalid fixture refused with
// its expected finding: stage, code, line and path. Every fixture is listed
// here, and every listed one exists.
//
// @test-link [[req_validator]]
// @test-link [[entity_scenario_finding]]
// @test-link [[rule_validator_reference_checks]]
// @test-link [[rule_supported_topology]]
// @test-link [[rule_topology_several_segments]]
// @test-link [[rule_journey_mix_model]]
// @test-link [[rule_inactive_segment]]
// @test-link [[rule_scenario_size_limits]]
// @test-link [[rule_scenario_yaml_strict_subset]]
// @test-link [[rule_scenario_input_bounded]]
// @test-link [[rule_scenario_folder_layout]]
// @test-link [[req_contract_segments]]
// @test-link [[req_offer_effects]]
// @test-link [[specification_offer_effects_registry]]
// @test-link [[rule_validator_hardware_checks]]
// @test-link [[rule_boxes_on_sites]]
// @test-link [[req_sites]]
// @test-link [[rule_shared_premises_network_is_the_landlords]]
// @test-link [[rule_site_box_never_resized]]
// @test-link [[rule_scenario_hardware_models]]
func TestInvalidFixtures(t *testing.T) {
	reg := standIns(t)
	cat := testCatalogue(t, reg)
	files, err := filepath.Glob(filepath.Join(invalidDir, "*.*"))
	if err != nil {
		t.Fatal(err)
	}
	folders, err := filepath.Glob(filepath.Join(invalidDir, "*", FolderFile))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range append(files, folders...) {
		rel, _ := filepath.Rel(invalidDir, f)
		names = append(names, filepath.ToSlash(rel))
	}
	for name := range invalidFixtures {
		if !slices.Contains(names, name) {
			t.Errorf("%s: listed here but missing from %s", name, invalidDir)
		}
	}
	codes := map[string]bool{}
	for _, name := range names {
		if validatorFixtures[name] {
			continue // refused by the validator's stage 3 on a built game, checked in its package
		}
		t.Run(name, func(t *testing.T) {
			want, ok := invalidFixtures[name]
			if !ok {
				t.Fatalf("fixture %s has no expected finding in this test", name)
			}
			_, err := LoadFile(reg, cat, filepath.Join(invalidDir, name))
			fs, ok := err.(Findings)
			if !ok {
				t.Fatalf("LoadFile: %v (%T), want Findings", err, err)
			}
			if name == "too-many-refusals.yaml" {
				want = nil
				for i := 1; i <= maxRefusals; i++ {
					want = append(want, fixture{1, CodeAnchor, i + 3, "a" + strconv.Itoa(i)})
				}
				want = append(want, fixture{1, CodeTooMany, maxRefusals + 4, "a" + strconv.Itoa(maxRefusals+1)})
			}
			checkFindings(t, fs, want)
			for _, f := range fs {
				codes[f.Code] = true
			}
		})
	}

	// The file over 1 MiB, made here rather than committed.
	big := append(readFile(t, example), "\nbriefing2: |\n"...)
	big = append(big, bytes.Repeat([]byte("  line\n"), MaxFileSize/7)...)
	path := filepath.Join(t.TempDir(), "too-large.yaml")
	if err := os.WriteFile(path, big, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = LoadFile(reg, nil, path)
	fs, _ := err.(Findings)
	checkFindings(t, fs, []fixture{{1, CodeTooLarge, 0, ""}})
	codes[CodeTooLarge] = true

	// A fixture per rule: every code is met.
	for _, code := range []string{
		CodeTooLarge, CodeTooDeep, CodeSyntax, CodeEmpty, CodeMultipleDocuments, CodeAnchor, CodeAlias, CodeMergeKey,
		CodeExplicitTag, CodeDuplicateKey, CodeTooMany, CodeUnknownFormat, CodeUnsupportedVersion,
		CodeJSONSyntax, CodeJSONTrailingData, CodeJSONDuplicateKey,
		CodeUnknownField, CodeMissingField, CodeWrongType, CodeBadValue, CodeOutOfRange, CodeUnknownValue,
		CodeUnknownKind, CodeUnknownModel, CodeUnknownTiming, CodeUnknownAction, CodeNotWholeMin,
		CodeReservedID, CodeDuplicateID, CodeUnknownReference, CodeSizeForMismatch, CodeEndNotAfterStart,
		CodeSpanTooLong, CodeInstantOutside, CodeWindowReversed, CodeTimeoutTooShort, CodeRiseBelowFall,
		CodeCurrency, CodeSizeNotAvailable, CodeNoObjective, CodeIDNotFolderName,
		CodeDuplicateStepID, CodeFromUnknown, CodeFromNotEarlier, CodeCallNoLine, CodeTreeStart, CodeCallFromLeaf,
		CodeSelfCall, CodeCostNotForKind, CodeCostRequired, CodeWritesWithout, CodeRequiresAcross, CodeRequiresCycle,
		CodeBaseMemAboveRAM, CodeRecoverAfter, CodeMarketSize,
		CodeStartedInactive, CodeActivateNotInactive, CodeActivatedTwice, CodeAddAccountSegment, CodeAddAccountBackground,
		CodeAddExpenseBackground, CodeTargetRefused, CodeExpectNotForKind,
		CodeAccountNotInTerm, CodeAheadOnly, CodeAheadWithWhen, CodeLimitExceeded, CodeMinApdex,
		CodeModeNotForKind, CodeNoActiveSegment, CodeOfferAnswers, CodeOnWithDuring, CodePushInactive,
		CodePushTargetKind, CodeRefundOnContract, CodeRenewalOutside, CodeTargetRequired, CodePushObjective,
		CodeModelNotInCatalogue, CodeInvalidModel, CodePresetNotCovered, CodePartMisplaced, CodeArrayDisks,
		CodeInstalledAfterStart, CodeNetworkGearShared, CodeSiteBoxResized, CodeSiteWithoutLine,
		CodeNotHardwareSensor, CodeSensorTwice,
	} {
		if !codes[code] {
			t.Errorf("no fixture is refused with %s", code)
		}
	}
}

// The id is checked against the folder's name only when the file is read as
// a folder's scenario.yaml: the same content in a file of another name loads.
//
// @test-link [[rule_scenario_folder_layout]]
// @test-link [[entity_scenario_finding]]
func TestIDIsTheFolderName(t *testing.T) {
	reg := standIns(t)
	data := readFile(t, filepath.Join(invalidDir, "id-not-folder-name", FolderFile))
	other := filepath.Join(t.TempDir(), "first-server.yaml")
	if err := os.WriteFile(other, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(reg, nil, other); err != nil {
		t.Fatalf("the same content under another name: %v", err)
	}
	if _, err := Load(reg, data, Input{}); err != nil {
		t.Fatalf("the same content, read as no folder's: %v", err)
	}
	one(t, findings(t, reg, data, Input{Folder: "second-server"}), StageSemantics, CodeIDNotFolderName, "id")
	if _, err := Load(reg, data, Input{Folder: "first-server"}); err != nil {
		t.Fatalf("read as the scenario.yaml of a folder named first-server: %v", err)
	}
}

// A box's base_mem_mb, after defaults, is at most the RAM of its size and of
// every size in its availability list: one equal to the RAM loads, one
// above the RAM of a size it may be resized to is refused.
//
// @test-link [[rule_validator_reference_checks]]
// @test-link [[req_simplest_catalogue]]
func TestBaseMemoryAgainstRAM(t *testing.T) {
	reg := standIns(t)
	equal := edit(t, `size: vm-1}`, `size: vm-1, params: {base_mem_mb: 2048}}`)
	if _, err := Load(reg, equal, Input{}); err != nil {
		t.Fatalf("base_mem_mb equal to the RAM: %v", err)
	}
	// The box at vm-2 (4096 MB) may be resized to vm-1 (2048 MB).
	data := edit(t, `size: vm-1}`, `size: vm-2, params: {base_mem_mb: 3000}}`)
	f := one(t, findings(t, reg, data, Input{}), StageSemantics, CodeBaseMemAboveRAM, "architecture.boxes[0].params.base_mem_mb")
	if !strings.Contains(f.Message, "vm-1 (2048 MB)") || strings.Contains(f.Message, "vm-2") {
		t.Errorf("message %q names the wrong sizes", f.Message)
	}
}

// recover_after goes with recovery auto only.
//
// @test-link [[rule_crash_event]]
// @test-link [[rule_validator_reference_checks]]
func TestRecoverAfterWithAutoOnly(t *testing.T) {
	data := edit(t, `params: {recovery: manual}`, `params: {recovery: manual, recover_after: "10m"}`)
	one(t, findings(t, standIns(t), data, Input{}), StageSemantics, CodeRecoverAfter, "events[1].params.recover_after")
}

// A segment's market_size, when given, is at least its initial_customers:
// one below them is refused, one equal to them loads, and one left out loads.
//
// @test-link [[rule_validator_reference_checks]]
func TestMarketSizeAgainstInitialCustomers(t *testing.T) {
	for name, reg := range map[string]*registry.Set{"stand-ins": standIns(t), "real entries": realEntries(t)} {
		t.Run(name, func(t *testing.T) {
			below := edit(t, `per_month: 4}`, `per_month: 4, market_size: 9}`)
			f := one(t, findings(t, reg, below, Input{}), StageSemantics, CodeMarketSize, "customers.segments[0].acquisition.market_size")
			if !strings.Contains(f.Message, "9") || !strings.Contains(f.Message, "10") {
				t.Errorf("message %q does not name both counts", f.Message)
			}
			equal := edit(t, `per_month: 4}`, `per_month: 4, market_size: 10}`)
			if _, err := Load(reg, equal, Input{}); err != nil {
				t.Fatalf("market_size equal to initial_customers: %v", err)
			}
			if _, err := Load(reg, readFile(t, example), Input{}); err != nil {
				t.Fatalf("no market_size: %v", err)
			}
		})
	}
}

// journey is reserved, as every observable name: a box or a segment whose id
// is journey is refused.
//
// @test-link [[req_scenario_values]]
// @test-link [[specification_observable_names]]
func TestJourneyIsReserved(t *testing.T) {
	reg := standIns(t)
	rename := func(pairs ...string) []byte {
		return []byte(strings.NewReplacer(pairs...).Replace(string(readFile(t, example))))
	}
	box := rename("{id: db,", "{id: journey,", "to: db}", "to: journey}", "{box: db,", "{box: journey,", "db: [db-1]", "journey: [db-1]")
	f := one(t, findings(t, reg, box, Input{}), StageSemantics, CodeReservedID, "architecture.boxes[1].id")
	if !strings.Contains(f.Message, "journey") {
		t.Errorf("message %q does not name journey", f.Message)
	}
	segment := rename("id: bakeries", "id: journey", "from: bakeries", "from: journey")
	one(t, findings(t, reg, segment, Input{}), StageSemantics, CodeReservedID, "customers.segments[0].id")
	// The workloads' observables are named workload.<id>, so a segment
	// named workload would share their names; third_party is no
	// identifier.
	segment = rename("id: bakeries", "id: workload", "from: bakeries", "from: workload")
	one(t, findings(t, reg, segment, Input{}), StageSemantics, CodeReservedID, "customers.segments[0].id")
}

// realEntries is the registry with the real content entries.
func realEntries(t testing.TB) *registry.Set {
	t.Helper()
	reg := registry.NewSet()
	if err := content.Register(reg); err != nil {
		t.Fatal(err)
	}
	return reg
}

// Against the real entries, the per-rule fixtures of the checks keyed on
// parameter names give the same findings as against the stand-ins, the
// MS §10.4 example loads, and an objective whose on equals end loads.
//
// @test-link [[module_content]]
// @test-link [[req_simplest_catalogue]]
func TestRealEntries(t *testing.T) {
	reg := registry.NewSet()
	if err := content.Register(reg); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"timeout-too-short.yaml", "rise-time-below-fall-time.yaml", "unknown-reference-journey-step.yaml",
		"base-mem-above-ram.yaml", "recover-after-missing.yaml", "market-size-below-initial-customers.yaml",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := LoadFile(reg, nil, filepath.Join(invalidDir, name))
			fs, ok := err.(Findings)
			if !ok {
				t.Fatalf("LoadFile: %v (%T), want Findings", err, err)
			}
			checkFindings(t, fs, invalidFixtures[name])
		})
	}
	if _, err := LoadFile(reg, nil, example); err != nil {
		t.Fatalf("the MS §10.4 example: %v", err)
	}
	onEnd := edit(t, `params: {at_least: 8}}`, `params: {at_least: 8, on: "2027-02-15T00:00:00Z"}}`)
	if _, err := Load(reg, onEnd, Input{}); err != nil {
		t.Fatalf("an objective whose on equals end: %v", err)
	}
}
