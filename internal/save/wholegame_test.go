//go:build wholegame

// The whole-game golden set (MS §15.3), run by the whole-game checks only
// (make whole-game): behind the wholegame build tag, so go test ./...
// never plays a whole scenario (C34). Same layout as the short set.
package save_test

import (
	"flag"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
)

// wholeGameSet is the whole-game set's folder: one case per directory, a
// scenario played idle in the sources form (scenario.yaml and an empty
// actions.json), a reference solution as its recorded save.
// @test-link [[specification_golden_layout]]
var wholeGameSet = flag.String("whole-game-set", "../../testdata/wholegame", "the whole-game golden set's folder")

// TestWholeGame replays every case of the whole-game set as TestGolden
// replays the short set. With -update-golden it rewrites them: the idle
// case rebuilt from its sources, wherever its game now ends; a reference
// solution re-recorded, its end checks kept, and required to still win.
// @test-link [[rule_golden_replays]]
// @test-link [[rule_whole_game_checks_by_hand]]
// @test-link [[specification_golden_layout]]
func TestWholeGame(t *testing.T) {
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{}
	for _, name := range []string{saveFile, scenarioFile} {
		found, err := filepath.Glob(filepath.Join(*wholeGameSet, "*", name))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range found {
			cases[filepath.Dir(p)] = true
		}
	}
	if len(cases) == 0 {
		t.Skipf("the whole-game set is empty: no case under %s yet", *wholeGameSet)
	}
	ours := sameDir(t, *wholeGameSet, "../../testdata/wholegame")
	for _, dir := range slices.Sorted(maps.Keys(cases)) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			switch {
			case !*updateGolden:
				check(t, set, dir)
				// The repository's set: its files gain only the added
				// fields since v0.1 (spec D105), as the short set's do.
				if want, ok := wholeGameBeforeAdded[filepath.Base(dir)]; ok && ours {
					gainsOnlyTheAddedFields(t, dir, want, map[string]bool{})
				}
			case hasSources(t, dir):
				rewrite(t, set, dir)
			default:
				rerecordCase(t, set, dir)
			}
		})
	}
}

// wholeGameBeforeAdded are the SHA-256 of the repository's whole-game
// cases' result.json and stream.ndjson as v0.1 released them (tag v0.1),
// as beforeAdded holds the short set's. The streams' are v0.1's with
// first-server's briefing reworded in v0.4 (its game_started notice's
// last sentence; the player character's rewording, chunk 23), the one
// difference.
var wholeGameBeforeAdded = map[string][2]string{
	"first-server":          {"f11c4194d34b10c809d407c1683d246c011702e07a84c1a1513a9a01dc7d64e3", "928aaa767d6480464f61fa17b3986c0441d89696d13d84e4b59d2f064dd0e509"},
	"first-server-solution": {"829707a2be0276cb609f46cc91b6aa640790cdbe506767cfeae4192c6796a2b0", "253cb05bc9fa74880f3bf2b28c370cadab0d7bc665cdb32bc224fe1d6b3df81d"},
}

// sameDir says whether a and b name the same directory.
func sameDir(t *testing.T, a, b string) bool {
	t.Helper()
	ia, errA := os.Stat(a)
	ib, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(ia, ib)
}

// rerecordCase re-records a reference solution's case and writes its
// save, its result and its stream; one that no longer wins fails, naming
// the new end, and its files are left as they were.
// @test-link [[rule_reference_solutions_follow_model_changes]]
func rerecordCase(t *testing.T, set *registry.Set, dir string) {
	doc, err := save.ReadFile(filepath.Join(dir, saveFile))
	if err != nil {
		t.Fatal(err)
	}
	s, cut, err := rerecordSolution(set, doc)
	if err != nil {
		t.Fatalf("%s: %v", filepath.Base(dir), err)
	}
	write(t, dir, s, cut)
}
