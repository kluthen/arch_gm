//go:build webui

package webui

import "embed"

// Built reports whether the UI's files were built into the binary.
// @spec-link [[module_webui]]
const Built = true

// @spec-link [[module_webui]]
//
//go:embed all:dist
var dist embed.FS

// files are the UI's built files, dist/'s content at their root.
// @spec-link [[module_webui]]
var files = mustSub(dist, "dist")
