//go:build !webui

package webui

import "embed"

// Built reports whether the UI's files were built into the binary.
// @spec-link [[module_webui]]
const Built = false

//go:embed notbuilt/index.html
var notBuilt embed.FS

// files hold the one page served without the UI: "UI not built: run make
// build".
// @spec-link [[module_webui]]
var files = mustSub(notBuilt, "notbuilt")
