package cli

// @spec-link [[req_author_path]]

import (
	"errors"
	"fmt"
	"os"

	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// @spec-link [[api_author_commands]]
var authorNewCommand = command{
	group:   "author",
	name:    "new",
	usage:   "<scenario.yaml> --save <game.json> [--hardware <dir>]",
	summary: "start a game of a scenario in a save file, at tick 0",
	run:     runAuthorNew,
}

// runAuthorNew reads and checks the scenario, builds its game at tick 0
// and writes its save; a snapshot left beside the save by an earlier game
// is removed. Exit status: 0 success, 1 an invalid scenario, 2 usage or
// I/O error.
// @spec-link [[api_author_commands]]
// @spec-link [[specification_hardware_directory]]
func runAuthorNew(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	out := fs.String("save", "", "the save file to write")
	dir := fs.String("hardware", "hardware", "the hardware catalogue directory")
	pos, status, ok := authorArgs(fs, args, 1, 1)
	if !ok {
		return status
	}
	if *out == "" {
		fs.Usage()
		return exitUsage
	}
	set := registries()
	cat, ok := scenarioCatalogue(c, set, *dir, e)
	if !ok {
		return exitUsage
	}
	sc, err := scenario.LoadFile(set, cat, pos[0])
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: %s: %v\n", c.fullName(), pos[0], err)
		var findings scenario.Findings
		if errors.As(err, &findings) {
			return exitRejected
		}
		return exitUsage
	}
	s, err := session.New(set, sc)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: %s: %v\n", c.fullName(), pos[0], err)
		return exitRejected
	}
	if err := save.WriteFile(*out, s.Save()); err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: %v\n", c.fullName(), err)
		return exitUsage
	}
	if err := os.Remove(save.SnapshotPath(*out)); err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(e.stderr, "archgm %s: %v\n", c.fullName(), err)
		return exitUsage
	}
	st := s.State(view.Player)
	fmt.Fprintf(e.stdout, "new game of %s at tick %d, %s, saved to %s\n", sc.ID, st.Tick, zonesOf(st.Segments).at(st.Time), *out)
	return exitOK
}
