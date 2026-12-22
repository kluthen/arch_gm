package sim

import (
	"strings"
	"testing"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/registry"
)

// imagePolicies is a full copy of the Auth service's image on cloud object
// storage, a day old at the restore's start.
const imagePolicies = `  - {id: auth-img, what: image.service-a-1, kind: full, every: 1d, at: "23:00", where: [backups-1], retention: 14d,
      copies: [{at: "2027-01-03T00:00:00Z", target: backups-1}]}
`

func imageOf(extra ...string) map[string]string {
	m := map[string]string{"what": "image.service-a-1", "policy": "auth-img", "at": "2027-01-03T00:00:00Z", "from": "backups-1"}
	for i := 0; i+1 < len(extra); i += 2 {
		m[extra[i]] = extra[i+1]
	}
	return m
}

// encrypt makes box id encrypted and down, as chunk 13's ransomware will.
func encrypt(t *testing.T, g *Game, id string) int {
	t.Helper()
	i := boxIndex(t, g, id)
	g.forceEncrypted(i)
	g.changeBox(i, registry.BoxChange{To: registry.BoxDown}, g.tick, false)
	return i
}

func cloudRecoveryGame(t *testing.T) *Game {
	return restoreGame(t, imagePolicies)
}

// siteImageGame is the office app server with a day-old image copy on cloud
// object storage, restore offered; more are further edits of the fixture.
func siteImageGame(t *testing.T, more ...string) *Game {
	t.Helper()
	g := newHardwareGame(t, noDraws, edits([]string{
		`    - {id: db-1,    for: database, vcpu: 1, ram_mb: 2048,  disk_gb: 20,   price_per_month: "25.00"}`,
		`    - {id: db-1,    for: database, vcpu: 1, ram_mb: 2048,  disk_gb: 20,   price_per_month: "25.00"}
    - {id: s3, for: object_storage, price_gb_month: "0.023"}`,
		`    - {id: db,  kind: database, label: "Database",   size: db-1}`,
		`    - {id: db,  kind: database, label: "Database",   size: db-1}
    - {id: backups, kind: object_storage, label: "Backups", size: s3}`,
		"actions: [restart]", "actions: [restart, rebuild_array, restore]",
		"sizes: {app: [tower-1], db: [db-1]}", "sizes: {app: [tower-1], db: [db-1], backups: [s3]}",
		"\ncustomers:\n", "\npolicies:\n" + strings.NewReplacer("service-a-1", "app", "backups-1", "backups").Replace(imagePolicies) + "\ncustomers:\n"}, more)...)
	step(t, g, 60)
	g.TakeNotices()
	return g
}

func siteImage(extra ...string) map[string]string {
	m := imageOf(extra...)
	m["what"], m["from"] = "image.app", "backups"
	return m
}

// loseArray fails both disks of the office app server and swaps them.
func loseArray(t *testing.T, g *Game, swap bool) {
	t.Helper()
	eg := eventGame(g)
	eg.FailPart(partD1)
	eg.FailPart(partD2)
	if g.BoxState(boxApp) != registry.BoxDown || g.BoxCause(boxApp) != causeArrayLost {
		t.Fatalf("a lost array: box %v cause %q", g.BoxState(boxApp), g.BoxCause(boxApp))
	}
	if swap {
		eg.ReplacePart(partD1, "hdd-4tb-nas")
		eg.ReplacePart(partD2, "hdd-4tb-nas")
	}
}

// An image restore on a lost array: refused while the array holds a failed
// member (no_replacement), then the box restoring while it runs, billed as
// up, serving nothing; at its end the array is whole and in sync, the box
// booting, then up. rebuild_array is refused while it runs and the restore
// while v0.4's rebuild or reinstall does, both on path target.
//
// @test-link [[rule_bringing_a_box_back]]
// @test-link [[rule_restore_and_rebuild_exclusive]]
// @test-link [[rule_restoring_box_state]]
// @test-link [[specification_sim_recovery_record]]
func TestImageRestoreOnALostArrayEndsWithTheArrayInSync(t *testing.T) {
	g := siteImageGame(t)
	loseArray(t, g, false)
	b := restoreBlock(t, g, siteImage())
	if n := only(t, act(t, g, Action{Kind: "restore", Target: "app", Params: b})); n.Kind != NoticeActionFailed || field(n, "reason") != registry.ReasonNoReplacement {
		t.Fatalf("a failed member left: %+v; want action_failed no_replacement", n)
	}
	eg := eventGame(g)
	eg.ReplacePart(partD1, "hdd-4tb-nas")
	eg.ReplacePart(partD2, "hdd-4tb-nas")
	if r := g.CheckRestore(boxApp, b); r != nil {
		t.Fatalf("restore refused: %+v", r)
	}
	ns := act(t, g, Action{Kind: "restore", Target: "app", Params: b})
	if n, ok := noticeOf(ns, NoticeRestoreStarted); !ok || fieldOf(n, "what") != "image.app" {
		t.Fatalf("notices %+v; want restore_started of image.app", ns)
	}
	if g.BoxState(boxApp) != registry.BoxRestoring || !g.RestoreRunning(boxApp) || g.Recovering(boxApp) == false {
		t.Fatalf("box %v; want restoring", g.BoxState(boxApp))
	}
	if v := g.Restores(); len(v) != 1 || v[0].What != "image.app" || v[0].Box != "app" {
		t.Errorf("restores %+v", v)
	}
	// The exclusion, read through both records.
	if (rebuildArrayRefuser{}).refuse(g, boxApp) == nil {
		t.Error("rebuild_array is not refused while the image restore runs")
	}
	if r := g.CheckRestore(boxApp, b); r == nil || r.Code != registry.RefusalRestoreRunning || r.Path != "target" {
		t.Errorf("a second restore: %+v; want restore_running on target", r)
	}
	// A save in the middle resumes to the same state.
	r := roundTrip(t, g)
	if !r.RestoreRunning(boxApp) || r.boxlife.Recovery(boxApp) != recoveryImage {
		t.Error("the restored game lost the image restore")
	}
	for g.RestoreRunning(boxApp) {
		step(t, g, 60)
		if g.tick > 100_000 {
			t.Fatal("the image restore never ends")
		}
	}
	ns = g.TakeNotices()
	if n, ok := noticeOf(ns, NoticeRestoreFinished); !ok || fieldOf(n, "what") != "image.app" {
		t.Errorf("notices %+v; want restore_finished", ns)
	}
	if g.ArrayState(boxApp) != ArrayOK || g.BoxState(boxApp) != registry.BoxRestarting {
		t.Errorf("array %s, box %v; want ok and restarting", g.ArrayState(boxApp), g.BoxState(boxApp))
	}
	step(t, g, clk.Seconds(g.fleet.BootTime(boxApp))+1)
	if g.BoxState(boxApp) != registry.BoxUp || g.OwnWorkInProgress(boxApp) {
		t.Errorf("box %v after the boot; want up", g.BoxState(boxApp))
	}
}

// rebuildArrayRefuser reads rebuild_array's refusal as the session does.
type rebuildArrayRefuser struct{}

func (rebuildArrayRefuser) refuse(g *Game, box int) *registry.Refusal {
	e, err := g.set.Actions.Lookup("rebuild_array")
	if err != nil {
		panic(err)
	}
	return e.Impl.(registry.RefusingAction).Refuse(g, box, registry.Block{})
}

// v0.4's reinstall in progress refuses the restore button: hardware_work on
// target; a reinstall of the restore button refuses rebuild_array.
//
// @test-link [[rule_restore_and_rebuild_exclusive]]
func TestRestoreButtonAndRebuildArrayExcludeEachOther(t *testing.T) {
	g := siteImageGame(t)
	loseArray(t, g, true)
	if n := only(t, act(t, g, rebuildArrayOn("app"))); n.Kind != NoticeActionStarted {
		t.Fatalf("the reinstall: %+v", n)
	}
	for _, p := range []map[string]string{siteImage(), {"what": "image.app"}} {
		if r := g.CheckRestore(boxApp, restoreBlock(t, g, p)); r == nil || r.Code != registry.RefusalHardwareWork || r.Path != "target" {
			t.Errorf("the button over v0.4's reinstall: %+v; want hardware_work on target", r)
		}
	}
	h := siteImageGame(t)
	loseArray(t, h, true)
	act(t, h, Action{Kind: "restore", Target: "app", Params: restoreBlock(t, h, map[string]string{"what": "image.app"})})
	if !h.RestoreRunning(boxApp) || (rebuildArrayRefuser{}).refuse(h, boxApp) == nil {
		t.Error("rebuild_array is not refused while a reinstall of the button runs")
	}
	if h.OwnWorkInProgress(boxApp) {
		t.Error("the button's reinstall is v0.4's work")
	}
}

// A reinstall on a site box takes the box's reinstall_time, then the boot;
// a power cut fails an image restore, a notice with the copy untouched, the
// box back in the state it had before; a later restore starts again.
//
// @test-link [[rule_events_during_a_restore]]
// @test-link [[rule_bringing_a_box_back]]
func TestPowerCutFailsARestoreAndTheBoxIsBackDown(t *testing.T) {
	g := siteImageGame(t)
	loseArray(t, g, true)
	copies := g.front.Seam().Copies().Count()
	act(t, g, Action{Kind: "restore", Target: "app", Params: restoreBlock(t, g, siteImage())})
	step(t, g, 600)
	if !g.hardware.Power().CutPower(0, 3600, g.tick) {
		t.Fatal("no cut")
	}
	g.afterSite(0)
	g.hardware.Power().PowerOff(0)
	g.afterSite(0)
	ns := g.TakeNotices()
	if n, ok := noticeOf(ns, NoticeRestoreFailed); !ok || fieldOf(n, "reason") != "power_lost" {
		t.Fatalf("notices %+v; want restore_failed power_lost", ns)
	}
	if g.BoxState(boxApp) != registry.BoxDown || g.RestoreRunning(boxApp) || g.front.Seam().Transfers().Count() != 0 || g.front.Seam().Copies().Count() != copies ||
		g.boxlife.Recovery(boxApp) != recoveryNone {
		t.Errorf("box %v, restores %+v, transfers %d, copies %d", g.BoxState(boxApp), g.front.Seam().Restores().Recs(), g.front.Seam().Transfers().Count(), g.front.Seam().Copies().Count())
	}
	g.hardware.Power().PowerReturns(0)
	g.afterSite(0)
	step(t, g, 600)
	if g.BoxState(boxApp) != registry.BoxDown {
		t.Errorf("box %v after the power returned; want down, its array still lost", g.BoxState(boxApp))
	}
	// The player starts it again.
	if ns := act(t, g, Action{Kind: "restore", Target: "app", Params: restoreBlock(t, g, siteImage())}); !g.RestoreRunning(boxApp) {
		t.Errorf("the second restore did not start: %+v", ns)
	}
}

// A disk failing without losing the array lets an image restore carry on;
// the array lost again beyond tolerance by its end fails it; the array lost
// during an image restore lets it carry on.
//
// @test-link [[rule_events_during_a_restore]]
// @test-link [[specification_sim_recovery_record]]
func TestImageRestoreCarriesOnAndFailsWhenTheArrayIsLostAtItsEnd(t *testing.T) {
	g := siteImageGame(t)
	loseArray(t, g, true)
	act(t, g, Action{Kind: "restore", Target: "app", Params: restoreBlock(t, g, siteImage())})
	eventGame(g).FailPart(partD1)
	if !g.RestoreRunning(boxApp) || g.BoxState(boxApp) != registry.BoxRestoring {
		t.Fatal("a disk failing stopped the restore")
	}
	eventGame(g).FailPart(partD2)
	if !g.RestoreRunning(boxApp) || g.BoxState(boxApp) != registry.BoxRestoring {
		t.Fatal("the array lost stopped the image restore")
	}
	for g.RestoreRunning(boxApp) {
		step(t, g, 60)
	}
	ns := g.TakeNotices()
	if n, ok := noticeOf(ns, NoticeRestoreFailed); !ok || fieldOf(n, "reason") != "array_lost" {
		t.Fatalf("notices %+v; want restore_failed array_lost", ns)
	}
	if g.BoxState(boxApp) != registry.BoxDown || g.ArrayState(boxApp) != ArrayLost || g.boxlife.Recovery(boxApp) != recoveryNone {
		t.Errorf("box %v, array %s", g.BoxState(boxApp), g.ArrayState(boxApp))
	}
}

// An encrypted box cannot run, site or cloud: a power return does not boot
// it, a restart is not offered and one queued fails encrypted; an image
// restore clears the encryption and boots the box.
//
// @test-link [[rule_encrypted_box_cannot_run]]
// @test-link [[rule_bringing_a_box_back]]
func TestEncryptedSiteBoxStaysDownUntilARestoreEnds(t *testing.T) {
	g := siteImageGame(t)
	app := encrypt(t, g, "app")
	if g.BoxCause(app) != causeEncrypted || g.boxlife.Runs(app) {
		t.Fatalf("cause %q, runs %v", g.BoxCause(app), g.boxlife.Runs(app))
	}
	g.hardware.Power().CutPower(0, 600, g.tick)
	g.afterSite(0)
	g.hardware.Power().PowerOff(0)
	g.afterSite(0)
	g.hardware.Power().PowerReturns(0)
	g.afterSite(0)
	step(t, g, 3600)
	if g.BoxState(app) != registry.BoxDown {
		t.Fatalf("a power return booted the encrypted box: %v", g.BoxState(app))
	}
	if n := only(t, act(t, g, Action{Kind: "restart", Target: "app", Params: registry.Block{}})); n.Kind != NoticeActionFailed || field(n, "reason") != registry.ReasonEncrypted ||
		g.BoxState(app) != registry.BoxDown {
		t.Errorf("a restart over encryption: %+v", n)
	}
	act(t, g, Action{Kind: "restore", Target: "app", Params: restoreBlock(t, g, siteImage())})
	if g.BoxState(app) != registry.BoxRestoring || !g.Encrypted(app) {
		t.Fatalf("box %v encrypted %v; want restoring, still encrypted", g.BoxState(app), g.Encrypted(app))
	}
	r := roundTrip(t, g)
	if !r.Encrypted(app) || !r.RestoreRunning(app) {
		t.Error("the encryption and the restore do not survive a save")
	}
	for n := 0; g.RestoreRunning(app); n++ {
		if step(t, g, 60); n > 200 {
			t.Fatalf("the restore never ends: %+v, transfers %+v", g.front.Seam().Restores().Recs(), g.front.Seam().Transfers().Recs())
		}
	}
	if g.Encrypted(app) {
		t.Error("the end of the restore left the box encrypted")
	}
	step(t, g, clk.Seconds(g.fleet.BootTime(app))+1)
	if g.BoxState(app) != registry.BoxUp {
		t.Errorf("box %v; want up", g.BoxState(app))
	}
}

// A reinstall names no copy: a cloud box encrypted is restoring for its
// reinstall_time (4 h by default), then boots, up and clear; restart and
// resize queued over it fail restoring; a save mid-reinstall resumes; a
// region's outage fails it, the box back down and still encrypted.
//
// @test-link [[rule_bringing_a_box_back]]
// @test-link [[rule_encrypted_box_cannot_run]]
// @test-link [[rule_events_during_a_restore]]
func TestReinstallOfACloudBox(t *testing.T) {
	g := cloudRecoveryGame(t)
	i := encrypt(t, g, "service-a-1")
	if n := only(t, act(t, g, Action{Kind: "resize", Target: "service-a-1", Params: registry.Block{"size": {Text: "vm-2"}}})); field(n, "reason") != registry.ReasonEncrypted {
		t.Errorf("a resize over encryption: %+v", n)
	}
	ns := act(t, g, Action{Kind: "restore", Target: "service-a-1", Params: restoreBlock(t, g, map[string]string{"what": "image.service-a-1"})})
	if n, ok := noticeOf(ns, NoticeRestoreStarted); !ok || fieldOf(n, "mode") != "reinstall" {
		t.Fatalf("notices %+v; want restore_started, reinstall", ns)
	}
	start := g.tick - 1
	if g.BoxState(i) != registry.BoxRestoring || !g.RestoreRunning(i) || g.OwnWorkInProgress(i) {
		t.Fatalf("box %v", g.BoxState(i))
	}
	if n := only(t, act(t, g, Action{Kind: "restart", Target: "service-a-1", Params: registry.Block{}})); field(n, "reason") != registry.ReasonRestoring {
		t.Errorf("a restart over a reinstall: %+v", n)
	}
	if v := g.Restores(); len(v) != 1 || v[0].Mode != "reinstall" || v[0].What != "image.service-a-1" || v[0].Progress <= 0 ||
		v[0].Policy != "" || v[0].From != "" || !v[0].At.IsZero() {
		t.Errorf("restores %+v", v)
	}
	r := roundTrip(t, g)
	if !r.boxlife.Reinstalling(i) || !r.Encrypted(i) {
		t.Error("a save mid-reinstall lost it")
	}
	h := roundTrip(t, g)
	h.front.Seam().Recovery().ForceRegionOutage(i)
	if n, ok := noticeOf(h.TakeNotices(), NoticeRestoreFailed); !ok || fieldOf(n, "reason") != "region_outage" || h.BoxState(i) != registry.BoxDown ||
		fieldOf(n, "policy") != "" || fieldOf(n, "from") != "" || fieldOf(n, "at") != "" ||
		!h.Encrypted(i) || h.boxlife.Reinstalling(i) {
		t.Errorf("a region's outage: %v encrypted %v", h.BoxState(i), h.Encrypted(i))
	}
	stepTo(t, g, start+4*3600-1)
	if g.BoxState(i) != registry.BoxRestoring {
		t.Fatalf("box %v before the reinstall time", g.BoxState(i))
	}
	step(t, g, 2)
	if g.BoxState(i) != registry.BoxRestarting || g.Encrypted(i) {
		t.Fatalf("box %v encrypted %v at the reinstall's end", g.BoxState(i), g.Encrypted(i))
	}
	step(t, g, clk.Seconds(g.fleet.BootTime(i))+1)
	if g.BoxState(i) != registry.BoxUp {
		t.Errorf("box %v after the boot", g.BoxState(i))
	}
}

// An image restore of a cloud box: the box restoring while the image moves,
// then booting; its copy named by policy, at and from; refused on a box that
// is up or on another box's image.
//
// @test-link [[rule_bringing_a_box_back]]
func TestImageRestoreOfACloudBox(t *testing.T) {
	g := cloudRecoveryGame(t)
	i := boxIndex(t, g, "service-a-1")
	if r := g.CheckRestore(i, restoreBlock(t, g, imageOf())); r == nil || r.Code != registry.RefusalInvalidParams || r.Param != registry.RestoreWhat {
		t.Errorf("an image restore on an up box: %+v; want invalid_params on what", r)
	}
	encrypt(t, g, "service-a-1")
	if r := g.CheckRestore(i, restoreBlock(t, g, imageOf("what", "image.service-b-1"))); r == nil || r.Param != registry.RestoreWhat {
		t.Errorf("another box's image: %+v", r)
	}
	if r := g.CheckRestore(i, restoreBlock(t, g, imageOf("at", "2027-01-02T00:00:00Z"))); r == nil || r.Param != registry.RestoreAt {
		t.Errorf("no such copy: %+v", r)
	}
	ns := startRestore(t, g, "service-a-1", imageOf())
	if _, ok := noticeOf(ns, NoticeRestoreStarted); !ok || g.BoxState(i) != registry.BoxRestoring {
		t.Fatalf("notices %+v, box %v", ns, g.BoxState(i))
	}
	took := runRestore(t, g, "service-a-1")
	// 45 min start (untested), 20 GB at 125 MB/s over 1.5: 20,480 MB, 246 s.
	if took < 2700+240 || took > 2700+260 {
		t.Errorf("the image restore took %d s", took)
	}
	if g.Encrypted(i) || g.BoxState(i) != registry.BoxRestarting {
		t.Errorf("box %v encrypted %v at the end", g.BoxState(i), g.Encrypted(i))
	}
	if o := g.RestoreOutcomes(); len(o) != 1 || !o[0].Succeeded || o[0].Data != "image.service-a-1" {
		t.Errorf("outcomes %+v", o)
	}
}

// A save with an encrypted box up, or a box restoring with no restore in
// progress, is refused on loading.
//
// @test-link [[specification_state_durability_section]]
// @test-link [[specification_sim_recovery_record]]
func TestDecodeRefusesAnInconsistentRecovery(t *testing.T) {
	for name, edit := range map[string]func(g *Game, i int){
		"an encrypted box up":    func(g *Game, i int) { g.forceEncrypted(i) },
		"restoring with nothing": func(g *Game, i int) { g.forceBoxState(i, registry.BoxRestoring) },
		"a reinstall, box up": func(g *Game, i int) {
			g.forceReinstall(i, registry.BoxDown, g.tick+10)
		},
	} {
		g := cloudRecoveryGame(t)
		edit(g, boxIndex(t, g, "service-a-1"))
		if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
			t.Errorf("%s: the save was accepted", name)
		}
	}
	g := cloudRecoveryGame(t)
	encrypt(t, g, "service-a-1")
	roundTrip(t, g)
}

// From afar an image restore or a reinstall of a site box needs its console:
// with the line down it fails unreachable when it applies; on site it
// starts; a cloud box needs none.
//
// @test-link [[rule_bringing_a_box_back]]
func TestImageRestoreAndReinstallFromAfarNeedTheConsole(t *testing.T) {
	for _, what := range []string{"image", "reinstall"} {
		g := siteImageGame(t)
		loseArray(t, g, true)
		eventGame(g).FailPart(partLine1)
		p := siteImage()
		if what == "reinstall" {
			p = map[string]string{"what": "image.app"}
		}
		n := only(t, act(t, g, Action{Kind: "restore", Target: "app", Params: restoreBlock(t, g, p)}))
		if n.Kind != NoticeActionFailed || field(n, "reason") != registry.ReasonUnreachable || n.Text != "Could not reach App server." {
			t.Errorf("%s from afar, line down: %+v; want action_failed unreachable", what, n)
		}
		g.forcePlayerAt(g.hardware.Power().Place(boxApp))
		ns := act(t, g, Action{Kind: "restore", Target: "app", Params: restoreBlock(t, g, p)})
		if _, ok := noticeOf(ns, NoticeRestoreStarted); !ok {
			t.Errorf("%s on site: %+v; want it started", what, ns)
		}
	}
}

// An accepted restore that changes nothing says the restore and its reason
// in words: a failed member left names no rebuild, a copy gone does not say
// "Could not reach".
//
// @test-link [[rule_bringing_a_box_back]]
func TestRestoreFailuresNameTheRestoreAndTheReason(t *testing.T) {
	g := siteImageGame(t)
	loseArray(t, g, false)
	n := only(t, act(t, g, Action{Kind: "restore", Target: "app", Params: restoreBlock(t, g, siteImage())}))
	if field(n, "reason") != registry.ReasonNoReplacement || !strings.HasPrefix(n.Text, "Restore of App server") || strings.Contains(n.Text, "Rebuild") {
		t.Errorf("no_replacement: %+v; want it said of the restore", n)
	}
	h := siteImageGame(t)
	b := restoreBlock(t, h, siteImage())
	loseArray(t, h, true)
	h.front.Seam().Copies().ForceSet()
	n = only(t, act(t, h, Action{Kind: "restore", Target: "app", Params: b}))
	if field(n, "reason") != registry.ReasonCopyGone || strings.Contains(strings.ToLower(n.Text), "could not reach") || !strings.HasPrefix(n.Text, "Restore of App server") {
		t.Errorf("copy_gone: %+v; want the restore's words, no 'could not reach'", n)
	}
}
