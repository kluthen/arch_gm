package cli

// @spec-link [[module_registry]]

import "github.com/kluthen/arch_gm/internal/registry"

// registries returns the binary's registry set: the entries every command
// reads scenarios against and generates the schema from. It holds no entry
// until v0.1's entries are registered here.
func registries() *registry.Set {
	return registry.NewSet()
}
