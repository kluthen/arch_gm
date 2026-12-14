package session

// The estimate of an unsaved policy (MS v0.5 §21.3, D483).
//
// @spec-link [[specification_v05_durability_view]]
// @spec-link [[rule_policy_estimate]]
// @spec-link [[rule_estimate_reveals_nothing_hidden]]

import (
	"encoding/json"
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/view"
)

// setPolicyKind is the action whose parameters an estimate request takes.
const setPolicyKind = "set_policy"

// PolicyEstimate is the estimate, labelled a projection, of the policy the
// parameters of set_policy describe, as the player's tool shows it before a
// save: from the game as it is now, no time moving and nothing queued,
// saved or logged. target names the policy it would replace ("" for a new
// one), which only an incremental policy's history reads. It is refused as
// set_policy refuses invalid parameters (invalid_params); a create changes
// nothing, a delete is refused on params.delete, and the policy tool must
// be among the actions available now (action_unavailable).
func (s *Session) PolicyEstimate(target string, params map[string]json.RawMessage) (view.Estimate, error) {
	listed, ok := s.Actions(view.Player).Find(setPolicyKind, "")
	if !ok {
		return view.Estimate{}, &Error{Code: CodeActionUnavailable,
			Message: setPolicyKind + " is not among the actions available now"}
	}
	if target != "" {
		id := registry.Param{Name: "target", Type: registry.Identifier}
		if _, errs := id.CheckValue(registry.Raw{Kind: registry.RawString, Text: target}); len(errs) > 0 {
			return view.Estimate{}, &Error{Code: CodeInvalidParams, Path: "target", Message: "target: " + errs[0].Msg}
		}
	}
	if _, del := params["delete"]; del {
		return view.Estimate{}, &Error{Code: CodeInvalidParams, Path: "params.delete",
			Message: "an estimate takes no delete: it is the estimate of settings"}
	}
	entry, err := s.set.Actions.Lookup(setPolicyKind)
	if err != nil { // a listed action is in the registry
		panic(fmt.Sprintf("session: listed action %q: %v", setPolicyKind, err))
	}
	block, perr := checkParams(entry.Params, listed.Params, params)
	if perr != nil {
		return view.Estimate{}, perr
	}
	if r := s.g.CheckEstimate(target, block); r != nil {
		return view.Estimate{}, &Error{Code: r.Code, Path: r.Path, Message: r.Message}
	}
	return view.EstimateOf(s.g.Estimate(target, registry.ReadPolicy(block))), nil
}
