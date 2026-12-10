---
id: module_webui
status: STABLE
type: MODULE
dependents: []
layer: ARCHITECTURE
priority: 2
version: 0.2
human_name: webui: the browser UI's files
tags: [v0.2, architecture, ui, build]
parents:
  - [[req_browser_ui]]
  - [[rule_one_engine_one_binary]]
---

# webui: the browser UI's files

## INTENT
The browser UI ships inside the archgm program, so the game stays one program started with one command, while the Go code still compiles and tests without the UI's toolchain.

## THE RULE / LOGIC
- internal/webui is the engine package that holds the UI's built files (the page, index.html, and its content-hashed assets, as the UI's build writes them into internal/webui/dist/) and serves them. It holds the files only: no rule of the game, and no HTTP policy.
- Under the build tag webui the files are embedded in the binary; make build builds the UI, then archgm with the tag. Without the tag (a plain go build or go test) the package holds one page instead, the notice "UI not built: run make build", so the engine needs no Node to compile or to test.
- Its interface, which the HTTP server's UI route (internal/httpapi) uses: Built, whether the UI's files were built in; Handler(), an http.Handler that answers a request with the file its path names ("/" naming the page), with that file's content type, and answers not found for a path that names no file; and whether a path names one of its files, so the HTTP server can tell an asset from one of the UI's own routes.
- Everything else of serving the UI is the HTTP server's, never this package's: the route beside /v1/, GET and HEAD only, the Host and Origin checks, the security and caching headers, the fallback of a non-asset path to the page, and answering not found on a playtest server.

## TECHNICAL INTERFACE
internal/webui: embed.go (//go:build webui, the files of internal/webui/dist/ embedded), notbuilt.go (//go:build !webui, the "UI not built" page); Built; Handler() http.Handler; Has(path), the path lookup; webui.go (the handler and the lookup). make build (-tags webui).

## EXPECTATION
- A binary built with -tags webui serves the UI's page at / and each built asset at its path, with its content type.
- An untagged build serves the "UI not built: run make build" page at /, and go build ./... and go test ./... pass on a machine without Node.
- A path naming no file answers not found from the package's handler; Built is true only under the tag.
