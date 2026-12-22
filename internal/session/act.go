package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

// Act accepts an action on a box, a site or a part, or an answer to an
// open offer, for the tick the game is at, n: it returns n ("accepted,
// stamped tick n"), logs the action stamped n and queues it to apply in
// tick n's queue phase. Its checks, in order: the game has ended
// (game_ended); the action is not in the current listing
// (action_unavailable), as an answer to an offer not open is not; its
// parameters do not fit the listed action's (invalid_params, with the
// parameter's path), as a by given with a model needing no hands does;
// a box action's own refusal of a parameter the state rules out (a resize
// to a disk smaller than the box's data: disk_too_small, with the
// parameter's path);
// another action on the same target (boxes, sites and parts sharing one
// namespace), or another answer to the same offer, was accepted for this
// tick (already_pending). A refused action changes
// nothing and is not logged. params are raw JSON values, as a save holds
// them; an optional parameter left out stays out of the log.
// @spec-link [[api_session]]
// @spec-link [[rule_one_action_per_box_or_rule_per_tick]]
// @spec-link [[rule_action_stamped_with_current_tick]]
// @spec-link [[rule_unavailable_actions_absent]]
// @spec-link [[rule_denials_visible_but_blocked]]
// @spec-link [[rule_offer_answer_actions]]
// @spec-link [[specification_offer_answer_actions]]
func (s *Session) Act(kind, target string, params map[string]json.RawMessage) (int64, error) {
	if err := s.checkRunning(); err != nil {
		return 0, err
	}
	listed, ok := s.Actions(view.Player).Find(kind, target)
	if !ok {
		return 0, &Error{Code: CodeActionUnavailable,
			Message: fmt.Sprintf("%s on %q is not among the actions available now", kind, target)}
	}
	entry, err := s.set.Actions.Lookup(kind)
	if err != nil { // a listed action is in the registry
		panic(fmt.Sprintf("session: listed action %q: %v", kind, err))
	}
	block, perr := checkParams(entry.Params, listed.Params, params)
	if perr != nil {
		return 0, perr
	}
	if err := s.checkHandsFree(entry.Impl, block, params); err != nil {
		return 0, err
	}
	if err := s.checkRefused(entry.Impl, listed, block); err != nil {
		return 0, err
	}
	if err := s.checkPolicy(listed, target, block, params); err != nil {
		return 0, err
	}
	pending := s.pending.boxes
	switch listed.TargetKind {
	case avail.TargetOffer:
		pending = s.pending.offers
	case avail.TargetPolicy:
		pending = s.pending.policies
	}
	if pending[target] {
		return 0, &Error{Code: CodeAlreadyPending, Path: "target",
			Message: fmt.Sprintf("an action on %q was already accepted for tick %d", target, s.g.Tick())}
	}
	n := s.g.Tick()
	s.g.Queue(sim.Action{Kind: kind, Target: target, Params: block})
	pending[target] = true
	logged := save.Action{Tick: n, Kind: kind, Target: target, Params: map[string]json.RawMessage{}}
	for k, v := range params {
		logged.Params[k] = compact(v)
	}
	s.actions = append(s.actions, logged)
	return n, nil
}

// checkParams checks an action's parameters against the listed action's:
// none required missing, none not listed, an enum's value one of the
// listed enum's ids, every other value one its registry type accepts, a
// count at most its model's max_count. by,
// left out, takes the listed default doer, its first value; any other
// optional parameter left out stays out. It gives the checked block the
// simulation applies.
// @spec-link [[api_hardware_action_entries]]
// @spec-link [[rule_who_acts_on_a_repair]]
func checkParams(spec registry.Spec, listed map[string]avail.ParamChoice, params map[string]json.RawMessage) (registry.Block, *Error) {
	for _, name := range slices.Sorted(maps.Keys(params)) {
		if _, ok := listed[name]; !ok {
			return nil, invalidParam(name, "is not a parameter of this action")
		}
	}
	raw := registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{}}
	for _, p := range spec {
		choice := listed[p.Name]
		v, ok := params[p.Name]
		switch {
		case ok:
		case p.Name == registry.ParamBy && !p.Required && len(choice.Values) > 0:
			raw.Fields[p.Name] = registry.Raw{Kind: registry.RawString, Text: choice.Values[0].ID}
			continue
		case !p.Required:
			continue
		default:
			return nil, invalidParam(p.Name, "is missing")
		}
		r, err := rawOf(v)
		if err != nil {
			return nil, invalidParam(p.Name, "is not a JSON value")
		}
		if err := checkEnum(p.Name, choice, r); err != nil {
			return nil, err
		}
		raw.Fields[p.Name] = r
	}
	block, errs := spec.Check(raw)
	if len(errs) > 0 {
		return nil, invalidParam(errs[0].Path, errs[0].Msg)
	}
	if err := checkCount(block, listed); err != nil {
		return nil, err
	}
	return block, nil
}

// checkRefused gives a box action's own refusal of parameters the state
// rules out (disk_too_small), its path the parameter's.
//
// @spec-link [[rule_resize_action]]
func (s *Session) checkRefused(impl registry.Action, listed avail.ListedAction, block registry.Block) *Error {
	ra, ok := impl.(registry.RefusingAction)
	if !ok || listed.TargetKind != avail.TargetBox {
		return nil
	}
	box, ok := s.g.BoxIndex(listed.Target)
	if !ok {
		return nil
	}
	if r := ra.Refuse(s.g, box, block); r != nil {
		path := "params." + r.Param
		if r.Path != "" {
			path = r.Path
		}
		return &Error{Code: r.Code, Path: path, Message: r.Message}
	}
	return nil
}

// checkPolicy refuses a policy action (set_policy, backup) the state rules
// out (MS v0.5 §21.3): a target that is not an id, or not one the action
// may take, as invalid_params on target; a delete beside a setting or
// create on params.delete; settings stage 3 would refuse on their
// parameter; policy_exists and too_many_policies on target; a backup of no
// policy, of a continuous one, or of one whose run is in progress, on
// target.
//
// @spec-link [[rule_set_policy_action]]
// @spec-link [[rule_backup_button]]
// @spec-link [[specification_scenario_policies]]
func (s *Session) checkPolicy(listed avail.ListedAction, target string, block registry.Block, params map[string]json.RawMessage) *Error {
	if listed.TargetKind != avail.TargetPolicy {
		return nil
	}
	id := registry.Param{Name: "target", Type: registry.Identifier}
	if _, errs := id.CheckValue(registry.Raw{Kind: registry.RawString, Text: target}); len(errs) > 0 {
		return &Error{Code: CodeInvalidParams, Path: "target", Message: "target: " + errs[0].Msg}
	}
	if r := s.g.CheckPolicyAction(listed.Kind, target, block, slices.Sorted(maps.Keys(params))); r != nil {
		return &Error{Code: r.Code, Path: r.Path, Message: r.Message}
	}
	return nil
}

// checkHandsFree refuses a by given to a modelled action whose model needs
// no hands (install_part of an internet line, which its provider
// installs), whether or not the entry lists by for its other models.
// @spec-link [[api_hardware_action_entries]]
func (s *Session) checkHandsFree(impl registry.Action, block registry.Block, params map[string]json.RawMessage) *Error {
	ma, ok := impl.(registry.ModelAction)
	if _, given := params[registry.ParamBy]; !ok || !given || !ma.HandsFree(s.g, block) {
		return nil
	}
	return invalidParam(registry.ParamBy, fmt.Sprintf("is not taken with %s: its provider installs it", block[registry.ParamModel].Text))
}

// checkEnum refuses a value of a listed enum that is not one of its ids.
// @spec-link [[api_hardware_listing_options]]
func checkEnum(name string, choice avail.ParamChoice, r registry.Raw) *Error {
	if choice.Type != registry.Enum.String() ||
		(r.Kind == registry.RawString && slices.ContainsFunc(choice.Values, func(z avail.Option) bool { return z.ID == r.Text })) {
		return nil
	}
	ids := []string{}
	for _, z := range choice.Values {
		ids = append(ids, z.ID)
	}
	return invalidParam(name, fmt.Sprintf("must be one of %s", strings.Join(ids, ", ")))
}

// checkCount refuses a count above the chosen model's max_count.
// @spec-link [[api_hardware_listing_options]]
func checkCount(block registry.Block, listed map[string]avail.ParamChoice) *Error {
	count, ok := block[registry.ParamCount]
	if !ok {
		return nil
	}
	model := block[registry.ParamModel]
	for _, z := range listed[registry.ParamModel].Values {
		if z.ID == model.Text && z.MaxCount != nil && count.Int > *z.MaxCount {
			return invalidParam(registry.ParamCount, fmt.Sprintf("must be at most %d for %s", *z.MaxCount, z.ID))
		}
	}
	return nil
}

func invalidParam(name, msg string) *Error {
	return &Error{Code: CodeInvalidParams, Path: "params." + name, Message: fmt.Sprintf("parameter %s %s", name, msg)}
}

// rawOf reads one raw JSON value as a parameter value as a scenario file
// gives one: a string, a number written as it is, a boolean, null, a list
// or a block.
func rawOf(v json.RawMessage) (registry.Raw, error) {
	dec := json.NewDecoder(bytes.NewReader(v))
	dec.UseNumber()
	r, err := rawValue(dec)
	if err != nil {
		return registry.Raw{}, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return registry.Raw{}, errors.New("more than one value")
	}
	return r, nil
}

func rawValue(dec *json.Decoder) (registry.Raw, error) {
	tok, err := dec.Token()
	if err != nil {
		return registry.Raw{}, err
	}
	switch t := tok.(type) {
	case string:
		return registry.Raw{Kind: registry.RawString, Text: t}, nil
	case json.Number:
		return registry.Raw{Kind: registry.RawNumber, Text: t.String()}, nil
	case bool:
		return registry.Raw{Kind: registry.RawBool, Text: fmt.Sprint(t)}, nil
	case nil:
		return registry.Raw{Kind: registry.RawNull, Text: "null"}, nil
	case json.Delim:
		switch t {
		case '[':
			r := registry.Raw{Kind: registry.RawList, Items: []registry.Raw{}}
			for dec.More() {
				item, err := rawValue(dec)
				if err != nil {
					return registry.Raw{}, err
				}
				r.Items = append(r.Items, item)
			}
			_, err := dec.Token()
			return r, err
		case '{':
			r := registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{}}
			for dec.More() {
				key, err := dec.Token()
				if err != nil {
					return registry.Raw{}, err
				}
				name, _ := key.(string)
				if _, dup := r.Fields[name]; dup {
					return registry.Raw{}, fmt.Errorf("key %q given twice", name)
				}
				item, err := rawValue(dec)
				if err != nil {
					return registry.Raw{}, err
				}
				r.Fields[name] = item
			}
			_, err := dec.Token()
			return r, err
		}
	}
	return registry.Raw{}, fmt.Errorf("unexpected %v", tok)
}

// compact is a raw JSON value written compact; v was read as JSON.
func compact(v json.RawMessage) json.RawMessage {
	var b bytes.Buffer
	if err := json.Compact(&b, v); err != nil {
		panic(fmt.Sprintf("session: compacting a checked value: %v", err))
	}
	return b.Bytes()
}

// AlertSet accepts setting rule with condition, stamped with the tick the
// game is at. Its checks, in order: the game has ended (game_ended); rule
// is not an identifier (invalid_params); the condition is refused by the
// game (invalid_condition, unknown_observable); another alert action on
// rule was accepted for this tick (already_pending); the game holds rule
// (rule_exists); the rules held and the alert_set actions accepted for
// this tick already number 32 (too_many_rules).
func (s *Session) AlertSet(rule, condition string) (int64, error) {
	if err := s.checkAlert(rule); err != nil {
		return 0, err
	}
	if _, err := s.g.CheckCondition(condition); err != nil {
		var ce *sim.ConditionError
		if !errors.As(err, &ce) {
			panic(fmt.Sprintf("session: CheckCondition: %v", err))
		}
		return 0, &Error{Code: ce.Code, Path: "condition", Message: err.Error()}
	}
	if err := s.checkPending(rule); err != nil {
		return 0, err
	}
	if _, held := s.rule(rule); held {
		return 0, &Error{Code: CodeRuleExists, Path: "rule",
			Message: fmt.Sprintf("rule %q is already set: delete it first", rule)}
	}
	if len(s.g.Alerts())+s.pending.sets >= sim.MaxAlertRules {
		return 0, &Error{Code: CodeTooManyRules, Path: "rule",
			Message: fmt.Sprintf("a game holds at most %d alert rules", sim.MaxAlertRules)}
	}
	s.pending.sets++
	return s.queueAlert(sim.AlertAction{Kind: sim.AlertSet, Rule: rule, Condition: condition}), nil
}

// AlertDelete accepts deleting rule, stamped with the tick the game is at.
// Its checks, in order: game_ended; invalid_params; already_pending; the
// game does not hold rule (no_such_rule).
func (s *Session) AlertDelete(rule string) (int64, error) {
	if err := s.checkAlert(rule); err != nil {
		return 0, err
	}
	if err := s.checkPending(rule); err != nil {
		return 0, err
	}
	if _, held := s.rule(rule); !held {
		return 0, noSuchRule(rule)
	}
	return s.queueAlert(sim.AlertAction{Kind: sim.AlertDelete, Rule: rule}), nil
}

// AlertAck accepts acknowledging rule's alert, stamped with the tick the
// game is at. Its checks, in order: game_ended; invalid_params;
// already_pending; no_such_rule; the alert is not firing, or is already
// acknowledged (not_firing).
func (s *Session) AlertAck(rule string) (int64, error) {
	if err := s.checkAlert(rule); err != nil {
		return 0, err
	}
	if err := s.checkPending(rule); err != nil {
		return 0, err
	}
	a, held := s.rule(rule)
	if !held {
		return 0, noSuchRule(rule)
	}
	if a.State != sim.AlertFiring {
		return 0, &Error{Code: CodeNotFiring, Path: "rule",
			Message: fmt.Sprintf("rule %q's alert is %s, not firing", rule, a.State)}
	}
	return s.queueAlert(sim.AlertAction{Kind: sim.AlertAck, Rule: rule}), nil
}

// checkRunning refuses any action on an ended game with game_ended,
// carrying the player view's result.
// @spec-link [[rule_denials_visible_but_blocked]]
func (s *Session) checkRunning() *Error {
	if !s.g.Ended() {
		return nil
	}
	r, _ := s.Result(view.Player)
	return &Error{Code: CodeGameEnded, Message: "the game has ended", Result: &r}
}

// ruleParam is how a rule's id is checked: an identifier (MS §10.3).
var ruleParam = registry.Param{Name: "rule", Type: registry.Identifier}

// checkAlert is an alert action's first checks: the game runs, and the
// rule's id is an identifier.
func (s *Session) checkAlert(rule string) error {
	if err := s.checkRunning(); err != nil {
		return err
	}
	if _, errs := ruleParam.CheckValue(registry.Raw{Kind: registry.RawString, Text: rule}); len(errs) > 0 {
		return &Error{Code: CodeInvalidParams, Path: "rule", Message: errs[0].Msg}
	}
	return nil
}

// @spec-link [[rule_one_action_per_box_or_rule_per_tick]]
func (s *Session) checkPending(rule string) error {
	if s.pending.rules[rule] {
		return &Error{Code: CodeAlreadyPending, Path: "rule",
			Message: fmt.Sprintf("an alert action on rule %q was already accepted for tick %d", rule, s.g.Tick())}
	}
	return nil
}

func noSuchRule(rule string) *Error {
	return &Error{Code: CodeNoSuchRule, Path: "rule", Message: fmt.Sprintf("no rule %q is set", rule)}
}

// rule is the game's rule of that id and its alert's state.
func (s *Session) rule(id string) (sim.AlertStatus, bool) {
	for _, a := range s.g.Alerts() {
		if a.Rule == id {
			return a, true
		}
	}
	return sim.AlertStatus{}, false
}

// queueAlert queues a checked alert action and logs it, stamped with the
// tick the game is at, which it returns.
// @spec-link [[rule_alert_actions_are_player_actions]]
// @spec-link [[rule_action_stamped_with_current_tick]]
func (s *Session) queueAlert(a sim.AlertAction) int64 {
	n := s.g.Tick()
	s.g.QueueAlert(a)
	s.pending.rules[a.Rule] = true
	params := map[string]json.RawMessage{"rule": jsonString(a.Rule)}
	if a.Kind == sim.AlertSet {
		params["condition"] = jsonString(a.Condition)
	}
	s.actions = append(s.actions, save.Action{Tick: n, Kind: a.Kind, Params: params})
	return n
}

// jsonString is text as a JSON string, written as the save writes it:
// without HTML escaping.
func jsonString(text string) json.RawMessage {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(text); err != nil {
		panic(fmt.Sprintf("session: %v", err))
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}
