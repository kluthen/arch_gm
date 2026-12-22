package content

import (
	"fmt"
	"strconv"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// value is the parameter name of a checked block, of type t. The loader
// filled in every default, so a missing or mistyped value is a bug.
// @spec-link [[module_content]]
// @spec-link [[api_registry_entry_interfaces]]
func value(p registry.Block, name string, t registry.Type) registry.Value {
	v, ok := p[name]
	if !ok {
		panic(fmt.Sprintf("content: parameter %s missing from a checked block", name))
	}
	if v.Type != t {
		panic(fmt.Sprintf("content: parameter %s is a %v, not a %v", name, v.Type, t))
	}
	return v
}

// hours reads a checked list of 24 decimals, one per local hour.
// @spec-link [[module_content]]
func hours(p registry.Block, name string) [24]float64 {
	items := value(p, name, registry.List).Items
	if len(items) != 24 {
		panic(fmt.Sprintf("content: parameter %s has %d items, not 24", name, len(items)))
	}
	var out [24]float64
	for i, v := range items {
		out[i] = v.Decimal
	}
	return out
}

// durationText writes a model's default as a scenario writes a duration in
// whole seconds, largest unit first ("1h", "3d", "1h30m"). It stays apart
// from registry.DurationText on purpose: a default is positive and has no
// milliseconds, and anything else is a bug the panic names.
// @spec-link [[module_content]]
func durationText(d time.Duration) string {
	if d <= 0 || d%time.Second != 0 {
		panic(fmt.Sprintf("content: default duration %s is not a positive whole number of seconds", d))
	}
	var out string
	for _, u := range []struct {
		name string
		size time.Duration
	}{{"d", 24 * time.Hour}, {"h", time.Hour}, {"m", time.Minute}, {"s", time.Second}} {
		if n := d / u.size; n > 0 {
			out += strconv.FormatInt(int64(n), 10) + u.name
			d -= n * u.size
		}
	}
	return out
}
