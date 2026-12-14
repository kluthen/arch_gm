package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/view"
)

// The state's text prints each policy with its settings, next run, run in
// progress, window and last report, its estimate, the copies (the carried
// disk's place included), the restores in progress, the outcomes, the
// removable disks and the egress; an encrypted box says so.
//
// @test-link [[specification_v05_durability_view]]
func TestDurabilityText(t *testing.T) {
	free, line, secs := 100.0, 125.0, int64(82)
	d := view.Document{
		Boxes: []view.Box{{ID: "db", Kind: "database", Size: view.Size{ID: "db-1"}, Encrypted: true, Metrics: map[string]*int64{}}},
		Durability: &view.Durability{
			Policies: []view.Policy{{
				ID: "nightly", Settings: view.PolicySettings{What: "data.ledger", Kind: "full", Method: "image", Every: "1d", At: "01:00",
					Where: []string{"backups", "nas"}, Retention: "14d"},
				Estimate: view.Estimate{Projection: true, RunGB: 10, AskedMBs: 125, SourceMBs: 125, DiskSeconds: &secs, RestoreSeconds: &secs, WorstRPOSeconds: 86400,
					Targets: []view.TargetEstimate{{Target: "backups", Copies: 14, GB: 140, StorageMonthly: "3.22", EgressGB: 10, EgressPerRun: "0.90", LineMBs: &line, LineSeconds: &secs},
						{Target: "nas", Copies: 14, GB: 140, FreeGB: &free, StorageMonthly: "0.00"}}},
				NextRun: "2027-01-05T01:00:00Z", Running: &view.RunProgress{Target: "nas", Started: "2027-01-04T01:00:00Z", Progress: 0.5},
				Window:  &view.Window{From: "2027-01-03T01:00:00Z", To: "2027-01-04T00:59:59Z"},
				Reports: []view.RunReport{{Start: "2027-01-03T01:00:00Z", Outcome: "failed", Reason: "target_full", Target: "nas"}},
			}},
			Copies: []view.Copy{{Policy: "nightly", What: "data.ledger", Target: "removable.app", At: "2027-01-03T01:00:00Z", GB: 10, Test: "proved",
				LockedUntil: "2027-01-10T01:00:00Z", Disk: "r1", CarriedTo: "vault"}},
			Restores: []view.Restore{{Box: "db", What: "data.ledger", Mode: "full", Phase: "copy", Progress: 0.25, Paused: true, ExpectedEnd: "2027-01-04T08:00:00Z"},
				{Box: "db-spare", What: "data.ledger", Mode: "full", Phase: "start", Test: true, ExpectedEnd: "2027-01-04T09:00:00Z"}},
			Outcomes: []view.RestoreOutcome{{Time: "2027-01-04T06:00:00Z", Data: "ledger", Mode: "full", Policy: "nightly", Succeeded: true, RPOSecs: 3600, RPOGB: 10, RTOSecs: 7200}},
			Disks: []view.RemovableDisk{{Part: "r1", Box: "app", CarriedTo: "vault", Arrives: "2027-01-04T03:00:00Z", Policy: "nightly", Point: "2027-01-03T01:00:00Z"},
				{Part: "r2", Box: "app", At: "vault"}},
			Egress: view.Egress{UsedGB: 10, FreeGB: 100, PerGB: "0.09"},
		},
	}
	var b bytes.Buffer
	writeState(&b, localTimes{}, d)
	for _, want := range []string{
		"; encrypted\n",
		"policy nightly: full image of data.ledger to backups, nas, kept 14d, every 1d at 01:00; next run 2027-01-05T01:00:00Z; running to nas since 2027-01-04T01:00:00Z, 50%; restorable from 2027-01-03T01:00:00Z to 2027-01-04T00:59:59Z; last run failed at 2027-01-03T01:00:00Z, 0 GB (target_full on nas)\n",
		"  estimate (a projection): a run moves 10 GB",
		"target backups: 14 copies, 140 GB, no limit; egress 10 GB a run, 0.90; storage 3.22 a month; line 125 MB/s",
		"target nas: 14 copies, 140 GB of 100 GB free",
		"copy of data.ledger by nightly on removable.app at 2027-01-03T01:00:00Z: 10 GB, proved, locked until 2027-01-10T01:00:00Z, on disk r1 carried to vault\n",
		"restore of data.ledger into db: full, copy phase, 25%, paused, ends about 2027-01-04T08:00:00Z\n",
		"test of data.ledger into db-spare: full, start phase, 0%, ends about 2027-01-04T09:00:00Z\n",
		"restore outcome of ledger (full, policy nightly) at 2027-01-04T06:00:00Z: succeeded, RPO 1h",
		"removable disk r1 of app: carried to vault, arriving 2027-01-04T03:00:00Z, holding the copy of nightly at 2027-01-03T01:00:00Z\n",
		"removable disk r2 of app: at vault\n",
		"egress: 10 of 100 free GB used this month, 0.09 a GB after\n",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the state's text lacks %q:\n%s", want, b.String())
		}
	}
	never := view.Estimate{Targets: []view.TargetEstimate{{Target: "t"}}}
	b.Reset()
	writeEstimate(&b, "estimate", never)
	if !strings.Contains(b.String(), "never ends") {
		t.Errorf("an estimate that cannot end: %q", b.String())
	}
}

// The listing's text prints a restore entry's choices: its modes, its copies
// with the disk they are on, its windows, the test boxes and the reinstall.
//
// @test-link [[specification_v05_durability_view]]
func TestRestoreOfferText(t *testing.T) {
	var b bytes.Buffer
	writeActions(&b, avail.Listing{Actions: []avail.ListedAction{{Kind: "restore", Target: "db", Label: "Restore Database",
		Params: map[string]avail.ParamChoice{"what": {Type: "text"}},
		Restore: &avail.RestoreOffer{Reinstall: true, Whats: []avail.RestoreWhat{
			{What: "data.ledger", Modes: []string{"full", "point_in_time"},
				Copies: []avail.RestoreCopy{{Policy: "nightly", From: "removable.app", At: "2027-01-03T01:00:00Z", GB: 10, Test: "untested",
					LockedUntil: "2027-01-10T01:00:00Z", Disk: "r1", Site: "vault"}},
				Windows: []avail.RestoreWindow{{Policy: "pitr", From: "2027-01-03T01:00:00Z", To: "2027-01-04T00:00:00Z", Targets: []string{"backups"}}},
				Tests:   []string{"db-spare"}}}}}}})
	for _, want := range []string{
		"  data.ledger: modes full, point_in_time",
		"    copy policy nightly at 2027-01-03T01:00:00Z from removable.app: 10 GB, untested, locked until 2027-01-10T01:00:00Z, on disk r1 at vault",
		"    window policy pitr from 2027-01-03T01:00:00Z to 2027-01-04T00:00:00Z, full copies on backups",
		"    tests into db-spare",
		"  reinstall: what image.<box> alone",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the listing's text lacks %q:\n%s", want, b.String())
		}
	}
}

// game estimate answers the estimate of an unsaved policy and saves nothing,
// as text and as JSON; invalid parameters are refused.
//
// @test-link [[rule_policy_estimate]]
func TestGameEstimate(t *testing.T) {
	text, err := os.ReadFile("../../testdata/scenarios/valid/gateway-six-boxes/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := strings.NewReplacer(
		"id: gateway-six-boxes", "id: backups",
		`    - {id: db-1, for: database`, "    - {id: s3, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1, for: database",
		`size: db-1, data: {id: accounts, gb: 2}}`, "size: db-1, data: {id: accounts, gb: 2}}\n    - {id: backups-1, kind: object_storage, label: \"Backups\", size: s3}",
		"    db-auth-1: [db-1]", "    db-auth-1: [db-1]\n    backups-1: [s3]",
		"actions: [restart, resize]", "actions: [restart, resize, set_policy]",
	).Replace(string(text))
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "backups"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "backups", "scenario.yaml"), []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	ts := newTestServer(t, root, false, nil)
	t.Setenv(ServerEnv, ts.base)
	t.Setenv(GameEnv, "")
	game(t, 0, "new", "backups")
	args := []string{"estimate", "--param", "what=data.accounts", "--param", "kind=full", "--param", "every=1d",
		"--param", `where=["backups-1"]`, "--param", "retention=7d"}
	out, _ := game(t, 0, args...)
	if !strings.Contains(out, "estimate (a projection): a run moves 2 GB") || !strings.Contains(out, "target backups-1:") {
		t.Errorf("estimate: %q", out)
	}
	if out, _ := game(t, 0, append(args, "--json")...); !strings.Contains(out, `"projection": true`) {
		t.Errorf("estimate --json: %q", out)
	}
	game(t, 1, "estimate", "--param", "kind=weekly")
}
