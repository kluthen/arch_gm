package cli

// @spec-link [[req_headless_tools]]
// @spec-link [[module_validate]]
// @spec-link [[rule_validator_report_contents]]

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"

	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/validate"
)

// @spec-link [[module_cli_commands]]
var validateCommand = command{
	name:    "validate",
	usage:   "<scenario.yaml> [--json] [--write] [--hardware <dir>]",
	summary: "validate a scenario: well-formed, runs, every event felt or unnoticed as declared",
	run:     runValidate,
}

// runValidate validates the scenario and prints its report, as text or as
// the JSON document; --write also stores the document as validation.json
// beside a folder's scenario.yaml, whether the scenario is valid or not.
// Exit status: 0 valid, 1 invalid, 2 usage or I/O error.
// @spec-link [[module_cli_commands]]
// @spec-link [[specification_hardware_directory]]
func runValidate(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	asJSON := fs.Bool("json", false, "print the report as its JSON document")
	write := fs.Bool("write", false, "also write the JSON report as validation.json beside the folder's scenario.yaml")
	dir := fs.String("hardware", "hardware", "the hardware catalogue directory")
	pos, err := parseBenchArgs(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if len(pos) != 1 {
		fs.Usage()
		return exitUsage
	}
	path := pos[0]
	if *write && filepath.Base(path) != scenario.FolderFile {
		fmt.Fprintf(e.stderr, "archgm validate: --write needs a folder's %s, not %s\n", scenario.FolderFile, path)
		return exitUsage
	}

	set := registries()
	cat, ok := scenarioCatalogue(c, set, *dir, e)
	if !ok {
		return exitUsage
	}
	o, err := validate.File(set, cat, path)
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm validate: %s: %v\n", path, err)
		return exitUsage
	}
	r := o.Report()
	if *write {
		out := filepath.Join(filepath.Dir(path), validate.ReportFile)
		if err := validate.WriteFile(out, r); err != nil {
			fmt.Fprintf(e.stderr, "archgm validate: %v\n", err)
			return exitUsage
		}
	}
	if *asJSON {
		data, err := validate.Encode(r)
		if err == nil {
			_, err = e.stdout.Write(data)
		}
		if err != nil {
			fmt.Fprintf(e.stderr, "archgm validate: %v\n", err)
			return exitUsage
		}
	} else if err := o.WriteText(e.stdout); err != nil {
		return exitUsage
	}
	if !r.Valid {
		return exitRejected
	}
	return exitOK
}
