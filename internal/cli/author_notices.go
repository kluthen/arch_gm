package cli

import "github.com/kluthen/arch_gm/internal/httpapi"

// @spec-link [[api_author_commands]]
var authorNoticesCommand = command{
	group:   "author",
	name:    "notices",
	usage:   "<game.json> [--since <tick>] [--json]",
	summary: "print the notices emitted at or after a tick",
	run:     runAuthorNotices,
}

// @spec-link [[api_author_commands]]
func runAuthorNotices(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	since := fs.Int64("since", 0, "the first tick")
	asJSON := fs.Bool("json", false, "print the notices as JSON instead of short text")
	pos, status, ok := authorArgs(fs, args, 1, 1)
	if !ok {
		return status
	}
	return withSave(c, pos[0], e, func(a *authorGame) int {
		d := httpapi.Notices(a.s, a.timeline(), *since)
		if *asJSON {
			return printJSON(c, e, d)
		}
		writeNotices(e.stdout, a.times, d.Notices)
		return exitOK
	})
}
