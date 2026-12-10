package live

import (
	"os"
	"path/filepath"
	"testing"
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
