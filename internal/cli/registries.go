package cli

// @spec-link [[module_registry]]
// @spec-link [[module_content]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
)

// registries returns the binary's registry set: v0.1's entries, which every
// command reads scenarios against and generates the schema from. A refused
// registration is a bug.
func registries() *registry.Set {
	s := registry.NewSet()
	if err := content.Register(s); err != nil {
		panic(fmt.Sprintf("cli: registering the entries: %v", err))
	}
	return s
}
