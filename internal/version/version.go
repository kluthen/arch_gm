// Package version holds the engine and API versions. It imports nothing, so
// that any package may read them (MS §5.1): the commands print them and the
// scenario loader names the engine in its format version refusal.
package version

// The versions archgm version prints.
// @spec-link [[module_internal_packages]]
const (
	EngineVersion = "0.5.2"
	APIVersion    = "1"
)
