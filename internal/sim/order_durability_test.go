package sim

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/durability"
)

// durPoint is what one point of the durability order tests compares: the
// notices since the point before (kind and fields), every box's state, the
// durability facts, the broken backups, the copies and the outcomes, and the
// state hash.
type durPoint struct {
	Notices, States, Facts, Broken, Copies, Outcomes, Hash string
}

func durPointOf(g *Game) durPoint {
	var ns, states []string
	for _, n := range g.TakeNotices() {
		s := string(n.Kind)
		for _, f := range n.Fields {
			s += fmt.Sprintf(" %s=%s", f.Name, f.Value)
		}
		ns = append(ns, s)
	}
	for i, id := range g.Boxes() {
		states = append(states, fmt.Sprintf("%s=%v", id, g.BoxState(i)))
	}
	return durPoint{strings.Join(ns, " | "), strings.Join(states, ","), g.DurabilityFacts(),
		fmt.Sprint(g.BrokenBackups()), fmt.Sprintf("%+v", g.Copies()), fmt.Sprintf("%+v", g.RestoreOutcomes()), g.Hash()}
}

// durGame is the restore game with a continuous policy shipping the main
// data's log and a broken backup active on it, run to 2027-01-04 03:00.
func durGame(t *testing.T) *Game {
	t.Helper()
	g := restoreGame(t, restorePolicies+`  - {id: main-pitr, what: data.main, kind: continuous, where: [backups-1], retention: 7d}
`, hotelWrite, "{box: db-main-1, cpu_ms: 2, writes_kb: 1024}",
		"events: []", "events:\n  - {id: bb, kind: backup_broken, target: data.main, timing: {at: \"2027-01-04T01:00:00Z\"}, expect: unnoticed}\n")
	step(t, g, 3600)
	return g
}

// beginOn presses restore on the box and steps one tick, leaving the notices.
func beginOn(t *testing.T, g *Game, box string, fields map[string]string) {
	t.Helper()
	b := restoreBlock(t, g, fields)
	if r := g.CheckRestore(boxIndex(t, g, box), b); r != nil {
		t.Fatalf("restore refused: %+v", r)
	}
	g.Queue(Action{Kind: "restore", Target: box, Params: b})
	step(t, g, 1)
}

// checkDurPoints compares the points with the values recorded from the code
// before the cut.
func checkDurPoints(t *testing.T, got, want []durPoint) {
	t.Helper()
	for k, p := range got {
		if k < len(want) && p != want[k] {
			t.Errorf("point %d:\n got %+v\nwant %+v", k+1, p, want[k])
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d points, want %d", len(got), len(want))
	}
}

// The order of effects of a restore's start and its end (map §6 rows 5 and
// 6): the record, the recovery record, the box restoring, the losses covered,
// the stored sizes, the expected end, the notice; then the record gone, the
// stored sizes, the box up, the copy's test, the broken backup revealed, the
// data's size, the losses settled, the outcome, the notice. Told by the
// notices, the boxes' states, the losses with their cover, the stored sizes,
// the copies, the outcomes and the state hash at each point, for a full
// restore of a copy with a loss to cover, a restore test into another box,
// and a restore of an unusable copy that reveals a broken backup.
//
// @test-link [[rule_restore_phases_and_time]]
// @test-link [[rule_restore_outcomes]]
// @test-link [[rule_broken_backup]]
func TestOrderOfARestoreStartAndEnd(t *testing.T) {
	var got []durPoint

	g := durGame(t)
	g.hand().DeleteData(0, 0.3, true)
	step(t, g, 60)
	g.TakeNotices()
	beginOn(t, g, "db-main-1", fullOf())
	got = append(got, durPointOf(g)) // 1: a full restore started, losses covered (the notice taken by startRestore)
	runRestore(t, g, "db-main-1")
	got = append(got, durPointOf(g)) // 2: it ended, the loss gone

	h := durGame(t)
	h.TakeNotices()
	beginOn(t, h, "db-main-1", fullOf("into", "db-auth-1"))
	got = append(got, durPointOf(h)) // 3: a test started
	runRestore(t, h, "db-auth-1")
	got = append(got, durPointOf(h)) // 4: the test ended, the copy proved

	u := durGame(t)
	u.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.Usable = false })
	u.hand().DeleteData(0, 0.3, true)
	step(t, u, 60)
	u.TakeNotices()
	beginOn(t, u, "db-main-1", fullOf())
	got = append(got, durPointOf(u)) // 5: a restore of an unusable copy started
	runRestore(t, u, "db-main-1")
	got = append(got, durPointOf(u)) // 6: it failed at its end, the broken backup revealed, the cover undone

	m := cloudRecoveryGame(t)
	encrypt(t, m, "service-a-1")
	m.TakeNotices()
	beginOn(t, m, "service-a-1", imageOf())
	got = append(got, durPointOf(m)) // 7: an image restore started on an encrypted box
	runRestore(t, m, "service-a-1")
	got = append(got, durPointOf(m)) // 8: it ended, the box booting

	n := cloudRecoveryGame(t)
	encrypt(t, n, "service-a-1")
	n.TakeNotices()
	beginOn(t, n, "service-a-1", imageOf())
	step(t, n, 100)
	n.TakeNotices()
	eventGame(n).RegionOutage(registry.DurationRange{From: 600e9, To: 600e9}, false)
	got = append(got, durPointOf(n)) // 9: the region's outage failed it, the box back as it was

	checkDurPoints(t, got, orderRestoreWant)
}

// orderRestoreWant are the points' values, taken from the code before the cut.
var orderRestoreWant = []durPoint{
	{Notices: "restore_started box=db-main-1 what=data.main mode=full policy=main-full from=backups-1 at=2027-01-03T00:00:00Z test=false expected_end=2027-01-04T03:56:15Z | shipping_stopped policy=main-pitr target=backups-1", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=restoring,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.007 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=51.687 enc=false; main gb=51.694 losses=[{tick:10800 share:0.3 noticed:true covered:true settled:false restored:false rpo:0 rto:0 b:0}]; accounts gb=2.000 losses=[]; ", Broken: "map[bb:active]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[]", Hash: "sha256:940450ca7d6eb2efc554c9ed12ce78ac8ebb6672bec53890ffbcd4ead08a2da1"},
	{Notices: "restore_finished box=db-main-1 what=data.main mode=full rpo_hours=27.02 rpo_gb=51.69 rto=3929 | shipping_caught_up policy=main-pitr", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=51.694 enc=false; main gb=50.000 losses=[]; accounts gb=2.000 losses=[]; ", Broken: "map[bb:active]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[{Tick:14789 Data:main Mode:full Policy:main-full From:backups-1 At:-86400 Test:false Succeeded:true RPOSecs:97260 RPOGB:51.694062499999745 RTOSecs:3929}]", Hash: "sha256:65de4288e2f84c2bea10cb3667c9b96d3ba52f7a75a593015fa1147087d86404"},
	{Notices: "restore_started box=db-auth-1 what=data.main mode=full policy=main-full from=backups-1 at=2027-01-03T00:00:00Z test=true expected_end=2027-01-04T03:55:15Z", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=50.000 enc=false; backups-1 stored=51.687 enc=false; main gb=51.687 losses=[]; accounts gb=2.000 losses=[]; ", Broken: "map[bb:active]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[]", Hash: "sha256:b763a2b5650dc2749358b3e43ec6e86a4240b9d2a1ba49b18cd2f08103f30c17"},
	{Notices: "test_finished policy=main-full from=backups-1 at=2027-01-03T00:00:00Z box=db-auth-1 usable=true duration=3315", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=52.203 enc=false; main gb=52.203 losses=[]; accounts gb=2.000 losses=[]; ", Broken: "map[bb:active]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:true Failed:false}]", Outcomes: "[{Tick:14115 Data:main Mode:full Policy:main-full From:backups-1 At:-86400 Test:true Succeeded:true RPOSecs:97200 RPOGB:51.687499999999744 RTOSecs:3315}]", Hash: "sha256:74457ee970b12b19c6c0f5b8f09ad1dec3a59c29c874eb61283712b83852878c"},
	{Notices: "restore_started box=db-main-1 what=data.main mode=full policy=main-full from=backups-1 at=2027-01-03T00:00:00Z test=false expected_end=2027-01-04T03:56:15Z | shipping_stopped policy=main-pitr target=backups-1", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=restoring,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.007 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=51.687 enc=false; main gb=51.694 losses=[{tick:10800 share:0.3 noticed:true covered:true settled:false restored:false rpo:0 rto:0 b:0}]; accounts gb=2.000 losses=[]; ", Broken: "map[bb:active]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[]", Hash: "sha256:13e50ddf19227dc2e4f912ae4362e32bbce2c524d1c69606a857d51543c06147"},
	{Notices: "restore_failed box=db-main-1 what=data.main reason=copy_unusable policy=main-full from=backups-1 at=2027-01-03T00:00:00Z | shipping_caught_up policy=main-pitr", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=51.694 enc=false; main gb=51.694 losses=[{tick:10800 share:0.3 noticed:true covered:false settled:false restored:false rpo:0 rto:0 b:0}]; accounts gb=2.000 losses=[]; ", Broken: "map[bb:revealed]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:true}]", Outcomes: "[{Tick:14789 Data:main Mode:full Policy:main-full From:backups-1 At:-86400 Test:false Succeeded:false RPOSecs:97260 RPOGB:51.694062499999745 RTOSecs:3929}]", Hash: "sha256:d45765650aa1bd896f050b24b220b7f62c045de790a0747319e28a082ba7b5d3"},
	{Notices: "restore_started box=service-a-1 what=image.service-a-1 mode=full policy=auth-img from=backups-1 at=2027-01-03T00:00:00Z test=false expected_end=2027-01-04T02:49:06Z", States: "api-gateway-1=up,service-a-1=restoring,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=true; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=20.000 enc=false; main gb=50.002 losses=[]; accounts gb=2.000 losses=[]; ", Broken: "map[]", Copies: "[{Policy:auth-img What:image.service-a-1 Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:20 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[]", Hash: "sha256:779ca27fe2183381d95dcac7d7bf104dc0b4479dd920c94c9d80c65b6a036c7c"},
	{Notices: "restore_finished box=service-a-1 what=image.service-a-1 mode=full rpo_hours=26.00 rpo_gb=20 rto=2946", States: "api-gateway-1=up,service-a-1=restarting,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=20.000 enc=false; main gb=50.003 losses=[]; accounts gb=2.000 losses=[]; ", Broken: "map[]", Copies: "[{Policy:auth-img What:image.service-a-1 Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:20 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[{Tick:10146 Data:image.service-a-1 Mode:full Policy:auth-img From:backups-1 At:-86400 Test:false Succeeded:true RPOSecs:93600 RPOGB:20 RTOSecs:2946}]", Hash: "sha256:2bd03b4f51a1ac0efafb9554f8edb5e0bad1f6aeadf1827fc77ef1310bf1023e"},
	{Notices: "region_outage until=2027-01-04T02:11:41Z | restore_failed box=service-a-1 what=image.service-a-1 reason=region_outage policy=auth-img from=backups-1 at=2027-01-03T00:00:00Z", States: "api-gateway-1=up,service-a-1=down,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=true; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=20.000 enc=false; main gb=50.002 losses=[]; accounts gb=2.000 losses=[]; ", Broken: "map[]", Copies: "[{Policy:auth-img What:image.service-a-1 Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:20 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[{Tick:7301 Data:image.service-a-1 Mode:full Policy:auth-img From:backups-1 At:-86400 Test:false Succeeded:false RPOSecs:93600 RPOGB:20 RTOSecs:101}]", Hash: "sha256:8a0ec9e83280d85eba4bb719d119f680d9c7cd8301cf3a3b27ce96f117f541eb"},
}

// Ransomware (map §6 row 7): the copies, the logs; per box the encryption,
// the restore failed, the box down, the notice; then per data the loss and
// its notice. A restore into the database runs when it strikes.
//
// @test-link [[rule_ransomware_event]]
// @test-link [[rule_events_during_a_restore]]
func TestOrderOfRansomware(t *testing.T) {
	var got []durPoint
	g := durGame(t)
	g.TakeNotices()
	startRestore(t, g, "db-main-1", fullOf())
	step(t, g, 100)
	g.TakeNotices()
	got = append(got, durPointOf(g)) // 1: the restore running
	if !eventGame(g).Ransomware() {
		t.Fatal("no effect")
	}
	got = append(got, durPointOf(g)) // 2: ransomware struck
	step(t, g, 60)
	got = append(got, durPointOf(g)) // 3: a minute after
	checkDurPoints(t, got, orderRansomwareWant)
}

// orderRansomwareWant are the points' values, taken from the code before the cut.
var orderRansomwareWant = []durPoint{
	{Notices: "", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=restoring,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.009 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=51.678 enc=false; main gb=51.687 losses=[]; accounts gb=2.000 losses=[]; ", Broken: "map[bb:active]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[]", Hash: "sha256:3b360b6a248f414ca5ceddfe60423f7d6fb831400a58615de435d4b18142edae"},
	{Notices: "box_encrypted box=api-gateway-1 | box_encrypted box=service-a-1 | box_encrypted box=service-b-1 | box_encrypted box=service-c-1 | restore_failed box=db-main-1 what=data.main reason=ransomware policy=main-full from=backups-1 at=2027-01-03T00:00:00Z | box_encrypted box=db-main-1 | box_encrypted box=db-auth-1 | data_lost data=data.main cause=ransomware share=1 | data_lost data=data.accounts cause=ransomware share=1", States: "api-gateway-1=down,service-a-1=down,service-b-1=down,service-c-1=down,db-main-1=down,db-auth-1=down,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=true; service-a-1 stored=0.000 enc=true; service-b-1 stored=0.000 enc=true; service-c-1 stored=0.000 enc=true; db-main-1 stored=0.000 enc=true; db-auth-1 stored=0.000 enc=true; backups-1 stored=0.000 enc=false; main gb=51.687 losses=[{tick:10901 share:1 noticed:true covered:false settled:false restored:false rpo:0 rto:0 b:0}]; accounts gb=2.000 losses=[{tick:10901 share:1 noticed:true covered:false settled:false restored:false rpo:0 rto:0 b:0}]; ", Broken: "map[bb:active]", Copies: "[]", Outcomes: "[{Tick:10901 Data:main Mode:full Policy:main-full From:backups-1 At:-86400 Test:false Succeeded:false RPOSecs:97200 RPOGB:51.687499999999744 RTOSecs:101}]", Hash: "sha256:860d492a6a90668fff505e9249370e3a6b1a980e42e8b6ffe9116a068bb25daa"},
	{Notices: "", States: "api-gateway-1=down,service-a-1=down,service-b-1=down,service-c-1=down,db-main-1=down,db-auth-1=down,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=true; service-a-1 stored=0.000 enc=true; service-b-1 stored=0.000 enc=true; service-c-1 stored=0.000 enc=true; db-main-1 stored=0.000 enc=true; db-auth-1 stored=0.000 enc=true; backups-1 stored=0.000 enc=false; main gb=51.687 losses=[{tick:10901 share:1 noticed:true covered:false settled:false restored:false rpo:0 rto:0 b:0}]; accounts gb=2.000 losses=[{tick:10901 share:1 noticed:true covered:false settled:false restored:false rpo:0 rto:0 b:0}]; ", Broken: "map[bb:active]", Copies: "[]", Outcomes: "[{Tick:10901 Data:main Mode:full Policy:main-full From:backups-1 At:-86400 Test:false Succeeded:false RPOSecs:97200 RPOGB:51.687499999999744 RTOSecs:101}]", Hash: "sha256:b3150815f47188542589166562e4ff81a1446a814d29249ce92249327d77184f"},
}

// A region's outage (map §6 row 8): the notice; the restores failed per box;
// the losses; the copies; the logs. A restore into a cloud box runs, the data
// is lost with the region.
//
// @test-link [[rule_region_outage_event]]
// @test-link [[rule_events_during_a_restore]]
func TestOrderOfARegionOutage(t *testing.T) {
	var got []durPoint
	g := durGame(t)
	g.TakeNotices()
	startRestore(t, g, "db-main-1", fullOf())
	step(t, g, 100)
	g.TakeNotices()
	got = append(got, durPointOf(g)) // 1: the restore running
	if !eventGame(g).RegionOutage(registry.DurationRange{From: 7200e9, To: 7200e9}, true) {
		t.Fatal("no effect")
	}
	got = append(got, durPointOf(g)) // 2: the outage struck, data lost
	step(t, g, 60)
	got = append(got, durPointOf(g)) // 3: a minute after
	checkDurPoints(t, got, orderRegionWant)
}

// orderRegionWant are the points' values, taken from the code before the cut.
var orderRegionWant = []durPoint{
	{Notices: "", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=restoring,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.009 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=51.678 enc=false; main gb=51.687 losses=[]; accounts gb=2.000 losses=[]; ", Broken: "map[bb:active]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[]", Hash: "sha256:3b360b6a248f414ca5ceddfe60423f7d6fb831400a58615de435d4b18142edae"},
	{Notices: "region_outage until=2027-01-04T05:01:41Z | restore_failed box=db-main-1 what=data.main reason=region_outage policy=main-full from=backups-1 at=2027-01-03T00:00:00Z | data_lost data=data.main cause=region_outage share=1 | data_lost data=data.accounts cause=region_outage share=1", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=0.000 enc=false; main gb=51.687 losses=[{tick:10901 share:1 noticed:true covered:false settled:false restored:false rpo:0 rto:0 b:0}]; accounts gb=2.000 losses=[{tick:10901 share:1 noticed:true covered:false settled:false restored:false rpo:0 rto:0 b:0}]; ", Broken: "map[bb:active]", Copies: "[]", Outcomes: "[{Tick:10901 Data:main Mode:full Policy:main-full From:backups-1 At:-86400 Test:false Succeeded:false RPOSecs:97200 RPOGB:51.687499999999744 RTOSecs:101}]", Hash: "sha256:b42385e2eac5f02127e863597e47b4966a3bb44c852b9154217d71855603beee"},
	{Notices: "", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=0.000 enc=false; main gb=51.687 losses=[{tick:10901 share:1 noticed:true covered:false settled:false restored:false rpo:0 rto:0 b:0}]; accounts gb=2.000 losses=[{tick:10901 share:1 noticed:true covered:false settled:false restored:false rpo:0 rto:0 b:0}]; ", Broken: "map[bb:active]", Copies: "[]", Outcomes: "[{Tick:10901 Data:main Mode:full Policy:main-full From:backups-1 At:-86400 Test:false Succeeded:false RPOSecs:97200 RPOGB:51.687499999999744 RTOSecs:101}]", Hash: "sha256:f9da45f619ab6d59e54bc63da9397f706886b96cc283234ac63c4535c1b2ae09"},
}

// A restore test's end frees its box's room before the stored sizes are
// worked out again (map §6 row 6: the record gone, then the stored sizes).
// The test runs into the auth database, its disk of 67 GB filled by its
// writes to the room the copy leaves, in a game where nothing else works the
// stored sizes out again: from the test's end the database has its room
// back and its data grows.
//
// @test-link [[rule_restore_outcomes]]
func TestOrderOfARestoreTestEndAndItsRoom(t *testing.T) {
	var got []durPoint
	g := restoreGame(t, restorePolicies,
		`{id: s3, for: object_storage, price_gb_month: "0.023"}`,
		`{id: s3, for: object_storage, price_gb_month: "0.023"}
    - {id: db-s, for: database, vcpu: 2, ram_mb: 4096, disk_gb: 67, price_per_month: "50.00", iops: 6000, mb_s: 250}`,
		`label: "Auth database", size: db-1`, `label: "Auth database", size: db-s`,
		"    db-auth-1: [db-1]", "    db-auth-1: [db-s]",
		"follows: hotels}\n      steps:\n        - {box: api-gateway-1, cpu_ms: 1}",
		"follows: hotels}\n      steps:\n        - {box: api-gateway-1, cpu_ms: 1}\n        - {box: db-auth-1, cpu_ms: 1, writes_kb: 10240}")
	beginOn(t, g, "db-main-1", fullOf("into", "db-auth-1"))
	got = append(got, durPointOf(g)) // 1: the test started, its copy holding the database's room
	step(t, g, 600)
	got = append(got, durPointOf(g)) // 2: the database's disk full
	runRestore(t, g, "db-auth-1")
	got = append(got, durPointOf(g)) // 3: the test ended, the room freed
	step(t, g, 60)
	got = append(got, durPointOf(g)) // 4: a minute after, the data grown
	checkDurPoints(t, got, orderTestRoomWant)
}

// orderTestRoomWant are the points' values, taken from the code before the cut.
var orderTestRoomWant = []durPoint{
	{Notices: "restore_started box=db-auth-1 what=data.main mode=full policy=main-full from=backups-1 at=2027-01-03T00:00:00Z test=true expected_end=2027-01-04T02:55:15Z", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=50.000 enc=false; backups-1 stored=50.000 enc=false; main gb=50.002 losses=[]; accounts gb=16.062 losses=[]; ", Broken: "map[]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[]", Hash: "sha256:7754bb0d90c39e0fcaf741e738f47aa756ca259a40966d7a613713392f8ead9b"},
	{Notices: "", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=50.000 enc=false; backups-1 stored=50.000 enc=false; main gb=50.002 losses=[]; accounts gb=17.000 losses=[]; ", Broken: "map[]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:false Failed:false}]", Outcomes: "[]", Hash: "sha256:0c2fd795c620018ce48690ff4e769bc66944b99964b7484c6bbdcf88f3ca9b55"},
	{Notices: "test_finished policy=main-full from=backups-1 at=2027-01-03T00:00:00Z box=db-auth-1 usable=true duration=3315", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=50.000 enc=false; main gb=50.003 losses=[]; accounts gb=17.000 losses=[]; ", Broken: "map[]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:true Failed:false}]", Outcomes: "[{Tick:10515 Data:main Mode:full Policy:main-full From:backups-1 At:-86400 Test:true Succeeded:true RPOSecs:93600 RPOGB:50.00219726562534 RTOSecs:3315}]", Hash: "sha256:57716afe89fc20e6ebe9d87b174d54465540e3a321e9dc7b712d515a87b07960"},
	{Notices: "", States: "api-gateway-1=up,service-a-1=up,service-b-1=up,service-c-1=up,db-main-1=up,db-auth-1=up,backups-1=up", Facts: "api-gateway-1 stored=0.000 enc=false; service-a-1 stored=0.000 enc=false; service-b-1 stored=0.000 enc=false; service-c-1 stored=0.000 enc=false; db-main-1 stored=0.000 enc=false; db-auth-1 stored=0.000 enc=false; backups-1 stored=50.000 enc=false; main gb=50.003 losses=[]; accounts gb=17.088 losses=[]; ", Broken: "map[]", Copies: "[{Policy:main-full What:data.main Target:backups-1 At:2027-01-03 00:00:00 +0000 UTC GB:50 LockedUntil:0001-01-01 00:00:00 +0000 UTC Proved:true Failed:false}]", Outcomes: "[{Tick:10515 Data:main Mode:full Policy:main-full From:backups-1 At:-86400 Test:true Succeeded:true RPOSecs:93600 RPOGB:50.00219726562534 RTOSecs:3315}]", Hash: "sha256:958341fd06a2501f4b68675146487b34fe239c54d6c5c214bcc06a7c0691e91f"},
}
