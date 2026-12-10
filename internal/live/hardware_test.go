package live

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/sim"
)

// The driver reads the catalogue from its Hardware directory at every
// scenario load: a model file added there is usable at the next listing,
// without a restart; with no catalogue, a scenario naming catalogue models
// is listed broken.
//
// @test-link [[specification_hardware_directory]]
func TestDriverReadsTheCatalogueAtLoad(t *testing.T) {
	root, hw := t.TempDir(), t.TempDir()
	data, err := os.ReadFile("../../testdata/scenarios/valid/hardware-minimal/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "hardware-minimal"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hardware-minimal", "scenario.yaml"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := Open(Options{Set: registries(t), Scenarios: root, Hardware: hw, Clock: newFakeClock(),
		Logf: func(f string, a ...any) { t.Errorf(f, a...) }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Shutdown)
	loaded, broken, err := d.Scenarios()
	if err != nil || len(loaded) != 0 || len(broken) != 1 {
		t.Fatalf("an empty catalogue: %d loaded, %v broken (%v); want it broken", len(loaded), broken, err)
	}
	files, err := filepath.Glob("../../hardware/*.yaml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no catalogue file: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(hw, filepath.Base(f)), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	loaded, broken, err = d.Scenarios()
	if err != nil || len(loaded) != 1 || len(broken) != 0 {
		t.Fatalf("with the models added: %d loaded, %v broken (%v); want it loaded", len(loaded), broken, err)
	}
	if _, err := d.Create("hardware-minimal"); err != nil {
		t.Fatalf("Create: %v", err)
	}
}

// hardwareSetup is a driver on a fake clock whose scenarios root holds
// hardware-minimal with go_on_site available, and whose catalogue is the
// game master's.
func hardwareSetup(t *testing.T) (*fakeClock, *Game) {
	t.Helper()
	root := t.TempDir()
	data, err := os.ReadFile("../../testdata/scenarios/valid/hardware-minimal/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "  actions: [restart]\n", "  actions: [restart, go_on_site]\n", 1)
	if err := os.MkdirAll(filepath.Join(root, "hardware-minimal"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hardware-minimal", "scenario.yaml"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	clk := newFakeClock()
	d, err := Open(Options{Set: registries(t), Scenarios: root, Hardware: "../../hardware", Clock: clk,
		Logf: func(f string, a ...any) { t.Errorf(f, a...) }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Shutdown)
	g, err := d.Create("hardware-minimal")
	if err != nil {
		t.Fatal(err)
	}
	return clk, g
}

// A wait issued while the player travels returns with reason arrived at
// the arrival tick, its notices holding arrived_on_site; a wait whose since
// is at or before the arrival returns arrived at once.
//
// @test-link [[rule_wait_returns_on_arrival]]
// @test-link [[req_blocking_wait]]
func TestWaitReturnsOnArrival(t *testing.T) {
	clk, g := hardwareSetup(t)
	ok(t, g.Join())
	at, err := g.Act("go_on_site", "office", nil)
	ok(t, err)
	ch := waitFor(t, g, 60*time.Second, nil)
	ok(t, g.SetSpeed(speed(t, "1000")))
	clk.Advance(3 * time.Second)
	r := waited(t, g, ch)
	if arrival := at + 2400; r.Reason != WaitArrived || r.Tick != arrival+1 || !hasNotice(r.Notices, sim.NoticeArrivedOnSite) {
		t.Fatalf("the wait: %s at %d, notices %v; want arrived at %d", r.Reason, r.Tick, r.Notices, arrival+1)
	}
	since := at + 2400
	if r := wait(t, g, 0, &since); r.Reason != WaitArrived {
		t.Fatalf("a wait from the arrival: %+v", r)
	}
}
