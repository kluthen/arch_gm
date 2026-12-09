// web/ is the UI's npm project, not Go. This file makes it a module of its
// own, so that the engine's ./... never walks web/node_modules, where a
// package may ship Go sources.
module github.com/kluthen/arch_gm/web
