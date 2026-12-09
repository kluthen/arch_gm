//go:build webui

package webui

// @spec-link [[module_webui]]

import "embed"

// Built reports whether the UI's files were built into the binary.
const Built = true

//go:embed all:dist
var dist embed.FS

// files are the UI's built files, dist/'s content at their root.
var files = mustSub(dist, "dist")
