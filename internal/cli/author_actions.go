package cli

// @spec-link [[api_author_commands]]

import (
	"fmt"
	"io"
	"strings"

	"github.com/kluthen/arch_gm/internal/avail"

	"github.com/kluthen/arch_gm/internal/view"
)

var authorActionsCommand = command{
	group:   "author",
	name:    "actions",
	usage:   "<game.json> [--json]",
	summary: "list the actions available now",
	run:     runAuthorActions,
}

func runAuthorActions(c command, args []string, e *env) int {
	fs := newFlags(c, e)
	asJSON := fs.Bool("json", false, "print the actions listing instead of short text")
	pos, status, ok := authorArgs(fs, args, 1, 1)
	if !ok {
		return status
	}
	return withSave(c, pos[0], e, func(a *authorGame) int {
		l := a.s.Actions(view.Player)
		if *asJSON {
			return printJSON(c, e, l)
		}
		writeActions(e.stdout, l)
		return exitOK
	})
}

// writeActions prints the action listing in short text.
func writeActions(w io.Writer, l avail.Listing) {
	fmt.Fprintf(w, "actions at tick %d:\n", l.Tick)
	for _, act := range l.Actions {
		fmt.Fprintf(w, "%s %s: %s", act.Kind, act.Target, act.Label)
		for _, name := range sortedKeys(act.Params) {
			p := act.Params[name]
			ids := []string{}
			for _, z := range p.Values {
				ids = append(ids, z.ID)
			}
			if len(ids) > 0 {
				fmt.Fprintf(w, "; %s: %s", name, strings.Join(ids, ", "))
			} else {
				fmt.Fprintf(w, "; %s: %s", name, p.Type)
			}
		}
		fmt.Fprintln(w)
	}
	if l.MoreLocked {
		fmt.Fprintln(w, "more actions are locked")
	}
}
