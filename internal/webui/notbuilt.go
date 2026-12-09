//go:build !webui

package webui

// @spec-link [[module_webui]]

import "embed"

// Built reports whether the UI's files were built into the binary.
const Built = false

//go:embed notbuilt/index.html
var notBuilt embed.FS

// files hold the one page served without the UI: "UI not built: run make
// build".
var files = mustSub(notBuilt, "notbuilt")
