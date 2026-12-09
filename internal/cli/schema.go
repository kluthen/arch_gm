package cli

// @spec-link [[module_cli_commands]]
// @spec-link [[api_http_server]]
// @spec-link [[req_headless_tools]]
// @spec-link [[rule_scenario_schema_generated]]
// @spec-link [[entity_save_document]]
// @spec-link [[entity_validation_report]]
// @spec-link [[specification_state_stream]]

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"slices"

	"github.com/kluthen/arch_gm/internal/httpapi"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/stream"
	"github.com/kluthen/arch_gm/internal/validate"
)

var schemaCommand = command{
	name:    "schema",
	usage:   "<api|scenario|save|stream|validation-report>",
	summary: "print a JSON Schema",
	run:     runSchema,
}

// schemas are the documents archgm schema prints, by name.
var schemas = map[string]func(*registry.Set) ([]byte, error){
	"api":               func(*registry.Set) ([]byte, error) { return httpapi.Schema() },
	"scenario":          scenario.Schema,
	"save":              func(*registry.Set) ([]byte, error) { return save.Schema() },
	"stream":            func(*registry.Set) ([]byte, error) { return stream.Schema() },
	"validation-report": func(*registry.Set) ([]byte, error) { return validate.Schema() },
}

func runSchema(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return exitUsage
	}
	gen, ok := schemas[fs.Arg(0)]
	if !ok {
		u := &registry.UnknownError{What: "schema", Name: fs.Arg(0), Known: slices.Sorted(maps.Keys(schemas))}
		fmt.Fprintf(e.stderr, "archgm schema: %v\n", u)
		return exitUsage
	}
	out, err := gen(registries())
	if err != nil {
		fmt.Fprintf(e.stderr, "archgm schema: %v\n", err)
		return exitUsage
	}
	if _, err := e.stdout.Write(out); err != nil {
		return exitUsage
	}
	return exitOK
}
