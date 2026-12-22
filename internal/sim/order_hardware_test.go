package sim

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// dbGame is the hardware fixture with a database box db on the office site,
// a RAID 1 of d3 and d4 and the power supply p2, holding the data ledger of
// 5 GB, and an object storage box backups; a full backup of the ledger every
// day at 01:00 to backups, kept 30 days; no random draw; more are further
// edits of the fixture.
func dbGame(t *testing.T, more ...string) *Game {
	t.Helper()
	return newHardwareGame(t, noDraws, edits([]string{
		`    - {id: db-1,    for: database`,
		"    - {id: s3, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1,    for: database",
		`    - {id: db,  kind: database, label: "Database",   size: db-1}`,
		`    - id: db
      kind: database
      label: "Database"
      size: db-1
      site: office
      data: {id: ledger, gb: 5}
      hardware:
        array:
          level: raid1
          disks:
            - {id: d3, model: hdd-4tb-nas, installed: "2025-03-01T00:00:00Z"}
            - {id: d4, model: hdd-4tb-nas, installed: "2025-03-01T00:00:00Z"}
        psus: [{id: p2, model: psu-550w}]
    - {id: backups, kind: object_storage, label: "Backups", size: s3}`,
		"availability:\n  actions: [restart]\n  sizes: {app: [tower-1], db: [db-1]}",
		"availability:\n  actions: [restart, rebuild_array, restore]\n  sizes: {app: [tower-1], db: [db-1], backups: [s3]}",
		"\ncustomers:\n",
		"\npolicies:\n  - {id: ledger-full, what: data.ledger, kind: full, every: 1d, at: \"01:00\", where: [backups], retention: 30d}\n\ncustomers:\n"}, more)...)
}

// orderPoint is what one point of the order tests compares: the kinds of the
// notices since the point before, every box's state, the state hash and the
// hardware's next instant.
type orderPoint struct {
	Kinds, States, Hash string
	Next                int64
}

func pointOf(g *Game) orderPoint {
	var kinds, states []string
	for _, n := range g.TakeNotices() {
		kinds = append(kinds, string(n.Kind))
	}
	for i, id := range g.Boxes() {
		states = append(states, fmt.Sprintf("%s=%v", id, g.BoxState(i)))
	}
	return orderPoint{strings.Join(kinds, ","), strings.Join(states, ","), g.Hash(), g.HardwareNext()}
}

// The order of effects of a box's change, of a part failing, of power off
// and back and of a reinstall ending (map §6 rows 1 to 4), on a database
// restoring its data from the first copy when both its disks fail, then its
// site's power cut and returned, its disks replaced, its array rebuilt and
// reinstalled; the notices' kinds, the boxes' states, the state hash and the
// hardware's next instant at each point are those of the code before the
// cut. A part failing hands on "restore failed" before "data lost".
//
// @test-link [[specification_sim_fact_hand_on]]
// @test-link [[rule_hardware_instants_order_in_a_tick]]
// @test-link [[rule_failures_on_one_tick_ordered]]
func TestOrderOfAHardwareChange(t *testing.T) {
	g := dbGame(t)
	var got []orderPoint
	mark := func() { got = append(got, pointOf(g)) }
	db := boxIndex(t, g, "db")
	step(t, g, 2*86400)
	mark() // 1: two days played
	cs := g.Copies()
	if len(cs) == 0 {
		t.Fatal("no copy after two days")
	}
	fields := map[string]string{"what": "data.ledger", "policy": "ledger-full", "at": registry.InstantText(cs[0].At), "from": "backups"}
	g.Queue(Action{Kind: "restore", Target: "db", Params: restoreBlock(t, g, fields)})
	step(t, g, 6)
	mark() // 2: a full restore started, 5 ticks ago
	eg := eventGame(g)
	for _, id := range []string{"d3", "d4"} {
		eg.FailPart(part(t, g, id))
	}
	step(t, g, 1)
	ns := g.TakeNotices()
	if i, j := noticeIndex(ns, NoticeRestoreFailed), noticeIndex(ns, NoticeDataLost); i < 0 || j < 0 || i > j {
		t.Errorf("notices %+v: want restore failed before data lost", ns)
	}
	got = append(got, pointOfNotices(g, ns)) // 3: both disks failed
	cut := registry.DurationRange{From: 600 * time.Second, To: 600 * time.Second}
	if !eg.CutPower(0, cut) {
		t.Fatal("the cut had no effect")
	}
	step(t, g, 1)
	mark() // 4: the site's power cut
	step(t, g, 600)
	mark() // 5: its power returned, the box booting
	step(t, g, 3600)
	for _, id := range []string{"d3", "d4"} {
		eg.ReplacePart(part(t, g, id), "hdd-4tb-nas")
	}
	g.TakeNotices()
	mark()                                                                // 6: both disks replaced
	got = append(got, pointOfNotices(g, act(t, g, rebuildArrayOn("db")))) // 7: the reinstall started
	a, ok := g.OwnAction(db)
	if !ok || a.Kind != actionReinstall {
		t.Fatalf("the box's action %+v %v, want a reinstall", a, ok)
	}
	stepTo(t, g, a.UpAt+1)
	mark() // 8: the reinstall ended, the box booting
	a, ok = g.OwnAction(db)
	if !ok || a.Kind != actionBoot {
		t.Fatalf("the box's action %+v %v, want a boot", a, ok)
	}
	stepTo(t, g, a.UpAt+1)
	mark() // 9: the boot ended

	h := newHardwareGame(t, noDraws)
	step(t, h, 60)
	degradedAndSwapped(t, h)
	n := only(t, act(t, h, rebuildArrayOn("app")))
	h.ForceRebuildHit(boxApp)
	stepTo(t, h, n.Tick+rebuildSeconds(4000, 150)+1)
	mark2 := pointOf(h)
	got = append(got, mark2) // 10: a rebuild failed

	for k, p := range got {
		if k < len(orderHardwareWant) && p != orderHardwareWant[k] {
			t.Errorf("point %d: %+v, want %+v", k+1, p, orderHardwareWant[k])
		}
	}
	if len(got) != len(orderHardwareWant) {
		t.Errorf("%d points, want %d", len(got), len(orderHardwareWant))
	}
}

func pointOfNotices(g *Game, ns []Notice) orderPoint {
	p := pointOf(g)
	p.Kinds = kindsOf(ns)
	return p
}

func noticeIndex(ns []Notice, k NoticeKind) int {
	for i, n := range ns {
		if n.Kind == k {
			return i
		}
	}
	return -1
}

func kindsOf(ns []Notice) string {
	var kinds []string
	for _, n := range ns {
		kinds = append(kinds, string(n.Kind))
	}
	return strings.Join(kinds, ",")
}

// orderHardwareWant are the ten points' values, taken from the code before
// the cut, in the test's order.
var orderHardwareWant = []orderPoint{
	{Kinds: "game_started", States: "app=up,db=up,backups=up", Hash: "sha256:3f95bd8b517ac21129906c3ecce639f9d1def245ebc272a50fa48530e0bbd33e", Next: -1},
	{Kinds: "restore_started", States: "app=up,db=restoring,backups=up", Hash: "sha256:e7355a8350fea9e55e060160070a700aab37a4dba4344c69ba6a01fdc7cbec76", Next: -1},
	{Kinds: "restore_failed,data_lost", States: "app=up,db=down,backups=up", Hash: "sha256:91a4c787137d0f2dd70cb33741b7f7c67a189da58a7086bc817316d2b701b5cc", Next: -1},
	{Kinds: "", States: "app=down,db=down,backups=up", Hash: "sha256:9ea6b3e3728c656d37f2f6ccfea93b89f33fbad7fe77efee2e1075ade6b7f4fa", Next: 173407},
	{Kinds: "", States: "app=restarting,db=restarting,backups=up", Hash: "sha256:867dd6309ff45adf35e26f2188fc1440ff071b0f702f4d3c5ec27f7b9ce4b372", Next: -1},
	{Kinds: "", States: "app=up,db=down,backups=up", Hash: "sha256:323926c16421870ce6ac584638b5eed6c566cfbb576d703ae7fbbf598526cd56", Next: -1},
	{Kinds: "action_started", States: "app=up,db=down,backups=up", Hash: "sha256:f05fb7d15f42864e0e705ddf5ff6fa765fe4e7475e2c0c495b02c1f81acc54b8", Next: 191408},
	{Kinds: "reinstall_finished", States: "app=up,db=restarting,backups=up", Hash: "sha256:4463e53fd20914cbcea7c561884d2e8cd86a0162b2f3cb5c43aec3b5d032a853", Next: -1},
	{Kinds: "", States: "app=up,db=up,backups=up", Hash: "sha256:fdf9fb2fbddf7885b03fdc0cd35abb9a9e83052952b6a218e7233777b9fe088f", Next: -1},
	{Kinds: "rebuild_failed", States: "app=down,db=up", Hash: "sha256:b8beb0222fba82996112dbfb1480e2bdfa47785bfe4800ef5de981770c0dde5e", Next: -1},
}

// A box changed while it boots after a reinstall: the hardware's end of the
// boot comes before the box's change, so the work is over when the box goes
// down (map §6 row 1), the same on the cut that brings it down.
//
// @test-link [[rule_hardware_instants_order_in_a_tick]]
func TestOrderOfAChangeDuringAReinstallBoot(t *testing.T) {
	g := dbGame(t)
	db := boxIndex(t, g, "db")
	step(t, g, 60)
	eg := eventGame(g)
	for _, id := range []string{"d3", "d4"} {
		eg.FailPart(part(t, g, id))
	}
	for _, id := range []string{"d3", "d4"} {
		eg.ReplacePart(part(t, g, id), "hdd-4tb-nas")
	}
	act(t, g, rebuildArrayOn("db"))
	a, ok := g.OwnAction(db)
	if !ok || a.Kind != actionReinstall {
		t.Fatalf("the box's action %+v %v, want a reinstall", a, ok)
	}
	stepTo(t, g, a.UpAt+1)
	if b, ok := g.OwnAction(db); !ok || b.Kind != actionBoot {
		t.Fatalf("the box's action %+v %v, want a boot", b, ok)
	}
	var got []orderPoint
	got = append(got, pointOf(g)) // 1: the reinstall ended, the box booting
	if !eg.CutPower(0, registry.DurationRange{From: 60 * time.Second, To: 60 * time.Second}) {
		t.Fatal("the cut had no effect")
	}
	step(t, g, 1)
	got = append(got, pointOf(g)) // 2: the power cut under the boot
	if b, ok := g.OwnAction(db); ok {
		t.Errorf("the box's action %+v after the cut, want none", b)
	}
	for k, p := range got {
		if p != changeDuringBootWant[k] {
			t.Errorf("point %d: %+v, want %+v", k+1, p, changeDuringBootWant[k])
		}
	}
}

var changeDuringBootWant = []orderPoint{
	{Kinds: "backup_failed,reinstall_finished", States: "app=up,db=restarting,backups=up", Hash: "sha256:d2e85f8df684ae0bc479de957d0df52a02d23b8af507b815876bc4ea955cae8f", Next: -1},
	{Kinds: "", States: "app=down,db=down,backups=up", Hash: "sha256:20716547b88e4a6c482b9e3bb1f22a69e393b3e31082ea9ec793f59c3a2b8d35", Next: 14521},
}
