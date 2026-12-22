// Package version holds the engine and API versions. It imports nothing, so
// that any package may read them (MS §5.1): the commands print them and the
// scenario loader names the engine in its format version refusal.
package version

// @spec-link [[module_internal_packages]]

// The versions archgm version prints.
const (
	EngineVersion = "0.5.2"
	APIVersion    = "1"
)
