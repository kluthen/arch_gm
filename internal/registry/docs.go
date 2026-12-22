package registry

// @spec-link [[req_generated_references]]

import (
	"errors"
	"strings"
)

// Doc is a registry entry's documentation (MS §10.5, item 4), from which the
// game master's catalogue and the player reference are generated. Every field
// is required.
// @spec-link [[rule_registry_entry_contract]]
type Doc struct {
	Summary       string // one line
	Teaches       string // what it teaches
	WhenToUse     string // the game master's guidance: when to use it
	TypicalValues string // the game master's guidance: typical values
	PlayerSees    string // what a player sees of it
}

// missing lists the documentation fields left empty.
// @spec-link [[rule_registry_entry_contract]]
func (d Doc) missing() []error {
	var errs []error
	for _, f := range []struct{ name, text string }{
		{"summary", d.Summary},
		{"teaches", d.Teaches},
		{"when to use", d.WhenToUse},
		{"typical values", d.TypicalValues},
		{"player sees", d.PlayerSees},
	} {
		if strings.TrimSpace(f.text) == "" {
			errs = append(errs, errors.New("no documentation: "+f.name))
		}
	}
	if strings.ContainsAny(strings.TrimSpace(d.Summary), "\n\r") {
		errs = append(errs, errors.New("the summary is more than one line"))
	}
	return errs
}
