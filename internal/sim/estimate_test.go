package sim

import (
	"reflect"
	"testing"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/sim/durability"
)

// withBackups are the edits giving the six-box fixture cloud object
// storage, then the policies given, then the edits after.
func withBackups(policies string, edits ...string) []string {
	return append([]string{
		`    - {id: db-1, for: database`,
		"    - {id: s3, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1, for: database",
		`    - {id: db-auth-1,     kind: database, label: "Auth database", size: db-1, data: {id: accounts, gb: 2}}`,
		`    - {id: db-auth-1,     kind: database, label: "Auth database", size: db-1, data: {id: accounts, gb: 2}}
    - {id: backups-1, kind: object_storage, label: "Backups", size: s3}`,
		"    db-auth-1: [db-1]", "    db-auth-1: [db-1]\n    backups-1: [s3]",
		"\ncustomers:\n", "\npolicies:\n" + policies + "\ncustomers:\n",
	}, edits...)
}

// Two policies, a full one to cloud object storage and an incremental one
// to the auth database then copied on to object storage.
const twoPolicies = `  - {id: main-full, what: data.main, kind: full, every: 1d, where: [backups-1], retention: 14d}
  - {id: main-incr, what: data.main, kind: incremental, full_every: 7d, every: 1d, where: [db-auth-1, backups-1], retention: 14d, throttle_mb_s: 20}
`

// The estimate's lines match a hand computation. The main data is 50 GB on
// a database at 250 MB/s; cloud lines run at 1,000 Mbit/s (125 MB/s);
// object storage at 1,000 MB/s and $0.023 a GB-month.
//
// main-full: a run is 50 GB, at the disk's 250 MB/s for 205 s (204.8);
// 14 copies of 50 GB, 700 GB, $16.10 a month; over the 125 MB/s line in
// 410 s (409.6); restored untested in 45 min plus 51,200 MB at 125 / 1.5
// MB/s, 615 s (614.4): 3,315 s; an RPO of a day.
//
// main-incr: an incremental is 5% of 50 GB a day, 2.5 GB, throttled at
// 20 MB/s: 128 s; 2 fulls and 12 incrementals kept, 130 GB, 98 GB free on
// the auth database (100 less its 2 GB), $2.99 a month on object storage;
// to the auth database at the 20 MB/s asked, 128 s, then on at the line's
// 125 MB/s, 21 s (20.48); restored from the auth database, the full and
// six links, 65 GB at 125 / 1.5 MB/s, 799 s (798.72), plus 45 min.
//
// @test-link [[rule_policy_estimate]]
// @test-link [[rule_backup_throttle]]
func TestEstimateMatchesAHandComputation(t *testing.T) {
	g := fixtureGame(t, sixBoxes, withBackups(twoPolicies)...)
	ps := g.Policies()
	full := g.Estimate(ps[0].ID, ps[0].Settings)
	want := Estimate{Projection: true, RunGB: 50, SourceMBs: 250, AskedMBs: 250, DiskSeconds: 205,
		RestoreSeconds: 2700 + 615, WorstRPOSeconds: 86400,
		Targets: []TargetEstimate{{Target: "backups-1", Copies: 14, GB: 700, StorageMonthly: money.Amount(16_100_000),
			LineMBs: 125, LineSeconds: 410}}}
	if !reflect.DeepEqual(full, want) {
		t.Errorf("main-full's estimate\n%+v\nwant\n%+v", full, want)
	}
	incr := g.Estimate(ps[1].ID, ps[1].Settings)
	want = Estimate{Projection: true, RunGB: 2.5, SourceMBs: 250, AskedMBs: 20, DiskSeconds: 128,
		RestoreSeconds: 2700 + 799, WorstRPOSeconds: 86400,
		Targets: []TargetEstimate{
			{Target: "db-auth-1", Copies: 14, GB: 130, FreeGB: 98, Bounded: true, LineMBs: 125, LineSeconds: 128},
			{Target: "backups-1", Copies: 14, GB: 130, StorageMonthly: money.Amount(2_990_000), LineMBs: 125, LineSeconds: 21},
		}}
	if !reflect.DeepEqual(incr, want) {
		t.Errorf("main-incr's estimate\n%+v\nwant\n%+v", incr, want)
	}
}

// A dump reads at most 100 GB/h and restores at 15 GB/h; an image's run is
// the box's image_gb; a continuous policy's RPO is its log segment, its
// space the writes within the retention at 5% a day.
//
// @test-link [[rule_dump_or_image_method]]
// @test-link [[rule_policy_estimate]]
func TestEstimateMethodsAndKinds(t *testing.T) {
	g := fixtureGame(t, sixBoxes, withBackups(`  - {id: dump, what: data.main, kind: full, method: dump, every: 1d, where: [backups-1], retention: 1d}
  - {id: image, what: image.api-gateway-1, kind: full, every: 1d, where: [backups-1], retention: 7d}
  - {id: log, what: data.main, kind: continuous, where: [backups-1], retention: 10d}
`)...)
	ps := g.Policies()
	dump := g.Estimate(ps[0].ID, ps[0].Settings)
	if dump.AskedMBs != durability.DumpReadMBs || dump.DiskSeconds != durability.TransferSeconds(50, durability.DumpReadMBs) ||
		dump.RestoreSeconds != 2700+durability.TransferSeconds(50, durability.DumpRestoreMBs/1.5) {
		t.Errorf("a dump: asked %v MB/s for %d s, restored in %d s", dump.AskedMBs, dump.DiskSeconds, dump.RestoreSeconds)
	}
	if dump.RestoreSeconds < 3*3600+20*60 {
		t.Errorf("50 GB restored from a dump at 10 GB/h in %d s; want over 5 h", dump.RestoreSeconds)
	}
	image := g.Estimate(ps[1].ID, ps[1].Settings)
	if image.RunGB != 20 || image.Targets[0].GB != 140 || image.Targets[0].Copies != 7 {
		t.Errorf("an image: run %v GB, %d copies of %v GB", image.RunGB, image.Targets[0].Copies, image.Targets[0].GB)
	}
	log := g.Estimate(ps[2].ID, ps[2].Settings)
	if log.WorstRPOSeconds != 60 || log.Targets[0].GB != 25 || log.Targets[0].Copies != 0 {
		t.Errorf("a continuous policy: RPO %d s, %v GB kept in %d copies", log.WorstRPOSeconds, log.Targets[0].GB, log.Targets[0].Copies)
	}
}

// The estimate reveals nothing hidden: a copy's usability and the data's
// write rate leave it unchanged until the data's size moves.
//
// @test-link [[rule_estimate_reveals_nothing_hidden]]
func TestEstimateRevealsNothingHidden(t *testing.T) {
	policy := `  - {id: p, what: data.main, kind: incremental, full_every: 7d, every: 1d, where: [backups-1], retention: 14d,
      copies: [{at: "2027-01-03T00:00:00Z", target: backups-1}]}
`
	calm := fixtureGame(t, sixBoxes, withBackups(policy)...)
	busy := fixtureGame(t, sixBoxes, withBackups(policy, hotelWrite, "{box: db-main-1, cpu_ms: 2, writes_kb: 200}")...)
	p := calm.Policies()[0]
	before := calm.Estimate(p.ID, p.Settings)
	if got := busy.Estimate(p.ID, p.Settings); !reflect.DeepEqual(got, before) {
		t.Errorf("a higher write rate shows in the estimate:\n%+v\n%+v", got, before)
	}
	calm.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.Usable = false })
	if got := calm.Estimate(p.ID, p.Settings); !reflect.DeepEqual(got, before) {
		t.Errorf("a copy's usability shows in the estimate:\n%+v\n%+v", got, before)
	}
}
