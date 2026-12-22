package cli

// @spec-link [[user_story_game_master_adds_a_hardware_model]]

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// @spec-link [[module_cli_commands]]
var hardwareCheckCommand = command{
	group:   "hardware",
	name:    "check",
	usage:   "[--hardware <dir>] [--scenarios <dir>]",
	summary: "check the hardware catalogue's model files and list the scenarios using each model",
	run:     runHardwareCheck,
}

// loadCatalogue reads the hardware catalogue directory against the part
// kinds of set, under the scenario reader's rules.
// @spec-link [[module_hardware_catalogue]]
func loadCatalogue(set *registry.Set, dir string) (*hardware.Catalogue, error) {
	return hardware.Load(dir, set.PartKinds, scenario.ReadRaw)
}

// runHardwareCheck checks every model file of the catalogue, reports each
// invalid one, and lists every valid model with the scenarios under the
// scenarios root that name it, read through the reader's node tree alone.
// Exit status: 0 every file valid, 1 some file invalid, 2 usage or I/O
// error.
// @spec-link [[module_cli_commands]]
// @spec-link [[module_hardware_catalogue]]
// @spec-link [[rule_published_model_never_changes_meaning]]
func runHardwareCheck(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	dir := fs.String("hardware", "hardware", "the hardware catalogue directory")
	root := fs.String("scenarios", "scenarios", "the scenarios root, one folder per scenario")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if fs.NArg() != 0 {
		fs.Usage()
		return exitUsage
	}
	cat, err := loadCatalogue(registries(), *dir)
	var faults hardware.Faults
	if err != nil && !errors.As(err, &faults) {
		fmt.Fprintf(e.stderr, "archgm hardware check: %v\n", err)
		return exitUsage
	}
	users, err := modelUsers(*root, e)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm hardware check: %v\n", err)
		return exitUsage
	}

	for _, f := range faults {
		fmt.Fprintln(e.stdout, f)
	}
	invalid := map[string]bool{}
	for _, f := range faults {
		invalid[f.File] = true
	}
	models := cat.Models()
	if len(invalid) > 0 {
		fmt.Fprintf(e.stdout, "%s: %d models valid, invalid files: %d\n", *dir, len(models), len(invalid))
	} else {
		fmt.Fprintf(e.stdout, "%s: %d models, every file valid\n", *dir, len(models))
	}
	tw := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
	for _, m := range models {
		used := "no scenario"
		if ids := users[m.ID]; len(ids) > 0 {
			used = strings.Join(ids, ", ")
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\n", m.ID, m.Kind, used)
	}
	if err := tw.Flush(); err != nil {
		return exitUsage
	}
	if len(invalid) > 0 {
		return exitRejected
	}
	return exitOK
}

// modelUsers reads every scenario folder under root and gives, for each
// model id a scenario's hardware.models names with use, the scenarios
// naming it in id order. A scenario the reader refuses is reported on
// stderr and skipped: judging it is the validator's work.
// @spec-link [[module_hardware_catalogue]]
// @spec-link [[rule_published_model_never_changes_meaning]]
func modelUsers(root string, e *env) (map[string][]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	users := map[string][]string{}
	for _, d := range entries { // in name order
		if !d.IsDir() {
			continue
		}
		path := filepath.Join(root, d.Name(), scenario.FolderFile)
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue // not a scenario folder
		}
		if err != nil {
			return nil, err
		}
		n, err := scenario.Read(data)
		if err != nil {
			fmt.Fprintf(e.stderr, "archgm hardware check: %s: not read, skipped:\n%v\n", path, err)
			continue
		}
		for _, id := range usedModels(n) {
			if ids := users[id]; len(ids) == 0 || ids[len(ids)-1] != d.Name() {
				users[id] = append(ids, d.Name())
			}
		}
	}
	return users, nil
}

// usedModels is every use of a scenario's hardware.models, in order.
func usedModels(top *scenario.Node) []string {
	var out []string
	models := field(field(top, "hardware"), "models")
	if models == nil || models.Kind != scenario.SequenceNode {
		return nil
	}
	for _, m := range models.Content {
		if u := field(m, "use"); u != nil && u.Kind == scenario.ScalarNode {
			out = append(out, u.Value)
		}
	}
	return out
}

// field is a mapping's value under key, or nil.
func field(n *scenario.Node, key string) *scenario.Node {
	if n == nil || n.Kind != scenario.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if k := n.Content[i]; k.Kind == scenario.ScalarNode && k.Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// scenarioCatalogue reads the catalogue for a command that loads a
// scenario file (validate, author new): a missing directory is no
// catalogue, an invalid model file is reported on stderr and left out,
// and any other error is reported and stops the command.
//
// @spec-link [[specification_hardware_directory]]
func scenarioCatalogue(c command, set *registry.Set, dir string, e *env) (*hardware.Catalogue, bool) {
	cat, faults, err := scenario.ReadCatalogue(set, dir)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm %s: %v\n", c.fullName(), err)
		return nil, false
	}
	for _, f := range faults {
		fmt.Fprintf(e.stderr, "archgm %s: warning: hardware catalogue: %s\n", c.fullName(), f)
	}
	return cat, true
}
