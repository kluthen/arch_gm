// Package save is the save document (MS §15.1) and, from a later chunk, the
// snapshot file: their types, their strict reading and their atomic
// writing, and nothing else. It imports internal/version and the standard
// library only (MS §5.1): replay, checkpoint verification and snapshot
// capture live in session, which uses this package.
package save

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/kluthen/arch_gm/internal/jsonschema"
	"github.com/kluthen/arch_gm/internal/version"
)

// The save format.
const (
	Format  = "archgm/save"
	Version = 1
)

// Status is how a game stands.
type Status string

// The statuses.
const (
	StatusInProgress Status = "in_progress"
	StatusEnded      Status = "ended"
)

// Document is a save. Its fields' order is the JSON's key order.
// @spec-link [[entity_save_document]]
// @spec-link [[rule_save_document_contents]]
type Document struct {
	Format      string       `json:"format"`
	Version     int          `json:"version"`
	Engine      string       `json:"engine"`
	Scenario    Scenario     `json:"scenario"`
	Tick        int64        `json:"tick"`
	Status      Status       `json:"status"`
	Actions     []Action     `json:"actions"`
	Checkpoints []Checkpoint `json:"checkpoints"`
}

// Scenario is the scenario a save plays, embedded.
type Scenario struct {
	ID string `json:"id"`
	// SHA256 is the canonical scenario JSON's hash, 64 lowercase
	// hexadecimal digits.
	SHA256 string `json:"sha256"`
	// Document is the canonical scenario JSON, as written.
	Document json.RawMessage `json:"document"`
}

// Action is an accepted player action, stamped with the tick it applied at.
type Action struct {
	Tick int64  `json:"tick"`
	Kind string `json:"kind"`
	// Target is the box acted on; empty, and left out, for the alert
	// actions.
	Target string `json:"target,omitempty"`
	// Params are the action's parameters, each a raw JSON value; written
	// {} when there is none, keys in byte order.
	Params map[string]json.RawMessage `json:"params"`
}

// Checkpoint is the state hash at the end of a game day.
type Checkpoint struct {
	Tick int64 `json:"tick"`
	// State is the state hash: sha256: then 64 lowercase hexadecimal
	// digits.
	State string `json:"state"`
}

// New is the save of a game not yet played: this engine's version, the
// scenario embedded, in progress at tick 0, no action and no checkpoint.
func New(scenarioID, sha256 string, document json.RawMessage) *Document {
	return &Document{
		Format:      Format,
		Version:     Version,
		Engine:      version.EngineVersion,
		Scenario:    Scenario{ID: scenarioID, SHA256: sha256, Document: document},
		Status:      StatusInProgress,
		Actions:     []Action{},
		Checkpoints: []Checkpoint{},
	}
}

var (
	hashSyntax  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	stateSyntax = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
)

// Check checks the document's own shape: what its content means (the
// scenario loading and hashing to its sha256, each action valid when
// applied, each checkpoint matching the replay) is the session's to check.
// The error wraps ErrInvalid.
// @spec-link [[entity_save_document]]
// @spec-link [[module_save]]
func (d *Document) Check() error {
	switch {
	case d.Format != Format:
		return invalid("format", "not a save: the format is %q, not %q", d.Format, Format)
	case d.Version != Version:
		return invalid("version", "version %d is not one this engine reads (%d)", d.Version, Version)
	case d.Engine == "":
		return invalid("engine", "empty: the engine version that wrote the save is required")
	case d.Scenario.ID == "":
		return invalid("scenario.id", "empty: the scenario's id is required")
	case !hashSyntax.MatchString(d.Scenario.SHA256):
		return invalid("scenario.sha256", "%q is not 64 lowercase hexadecimal digits", d.Scenario.SHA256)
	case !isObject(d.Scenario.Document):
		return invalid("scenario.document", "not a JSON object: the canonical scenario is required")
	case d.Tick < 0:
		return invalid("tick", "%d is negative", d.Tick)
	case d.Status != StatusInProgress && d.Status != StatusEnded:
		return invalid("status", "%q is neither in_progress nor ended", d.Status)
	}
	for i, a := range d.Actions {
		path := fmt.Sprintf("actions[%d]", i)
		switch {
		case a.Tick < 0:
			return invalid(path+".tick", "%d is negative", a.Tick)
		case i > 0 && a.Tick < d.Actions[i-1].Tick:
			return invalid(path+".tick", "%d is before the previous action's tick %d: actions are in the order they applied", a.Tick, d.Actions[i-1].Tick)
		case a.Kind == "":
			return invalid(path+".kind", "empty: an action names its kind")
		}
	}
	for i, c := range d.Checkpoints {
		path := fmt.Sprintf("checkpoints[%d]", i)
		switch {
		case c.Tick < 0:
			return invalid(path+".tick", "%d is negative", c.Tick)
		case i > 0 && c.Tick <= d.Checkpoints[i-1].Tick:
			return invalid(path+".tick", "%d does not follow the previous checkpoint's tick %d: checkpoint ticks strictly increase", c.Tick, d.Checkpoints[i-1].Tick)
		case c.Tick > d.Tick:
			return invalid(path+".tick", "%d is after the save's tick %d", c.Tick, d.Tick)
		case !stateSyntax.MatchString(c.State):
			return invalid(path+".state", "%q is not sha256: then 64 lowercase hexadecimal digits", c.State)
		}
	}
	return nil
}

func isObject(raw json.RawMessage) bool {
	b := bytes.TrimLeft(raw, " \t\r\n")
	return len(b) > 0 && b[0] == '{'
}

// Encode is the save as it is written: its shape checked, keys in the
// type's order, indented by two spaces, HTML escaping off, a final
// newline, an empty list written [] and empty params {}. Raw values are
// written compact, then indented with the rest, so a written save read and
// encoded again gives the same bytes.
// @spec-link [[entity_save_document]]
// @spec-link [[module_save]]
func Encode(d *Document) ([]byte, error) {
	if err := d.Check(); err != nil {
		return nil, err
	}
	out := *d
	out.Actions = make([]Action, len(d.Actions))
	for i, a := range d.Actions {
		if a.Params == nil {
			a.Params = map[string]json.RawMessage{}
		}
		out.Actions[i] = a
	}
	if out.Checkpoints == nil {
		out.Checkpoints = []Checkpoint{}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(&out); err != nil {
		return nil, fmt.Errorf("save: encoding: %w", err)
	}
	return b.Bytes(), nil
}

// Schema is the save's JSON Schema (draft 2020-12), generated from the
// document's types: what archgm schema save prints and
// schema/save-v1.schema.json holds. The embedded scenario refers to the
// scenario schema by its file name.
func Schema() ([]byte, error) {
	tick := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "integer", "minimum", 0) }
	scenario, err := closedObject(reflect.TypeFor[Scenario](), "The scenario played, embedded so the save plays anywhere.", map[string]*jsonschema.Obj{
		"id":       jsonschema.Describe("The scenario's id.", "type", "string", "minLength", 1),
		"sha256":   jsonschema.Describe("The canonical scenario JSON's SHA-256: the version played.", "type", "string", "pattern", hashSyntax.String()),
		"document": jsonschema.Describe("The scenario, embedded in its canonical JSON form.", "$ref", "scenario-v1.schema.json"),
	})
	if err != nil {
		return nil, err
	}
	action, err := closedObject(reflect.TypeFor[Action](), "", map[string]*jsonschema.Obj{
		"tick":   tick("The tick the action applied at; actions are in the order they applied."),
		"kind":   jsonschema.Describe("The action: restart, resize, alert_set, alert_delete or alert_ack.", "type", "string", "minLength", 1),
		"target": jsonschema.Describe("The box acted on; left out for the alert actions.", "type", "string"),
		"params": jsonschema.Describe("The action's parameters; {} when there is none.", "type", "object"),
	})
	if err != nil {
		return nil, err
	}
	checkpoint, err := closedObject(reflect.TypeFor[Checkpoint](), "", map[string]*jsonschema.Obj{
		"tick":  tick("The tick that ended the game day; checkpoint ticks strictly increase, none after the save's tick."),
		"state": jsonschema.Describe("The state hash at that tick.", "type", "string", "pattern", stateSyntax.String()),
	})
	if err != nil {
		return nil, err
	}
	top, err := closedObject(reflect.TypeFor[Document](), "", map[string]*jsonschema.Obj{
		"format":      jsonschema.Describe("The file's format.", "const", Format),
		"version":     jsonschema.Describe("The format version.", "enum", []int{Version}),
		"engine":      jsonschema.Describe("The engine version that wrote the save.", "type", "string", "minLength", 1),
		"scenario":    scenario,
		"tick":        tick("How far the game has been played."),
		"status":      jsonschema.Describe("How the game stands.", "type", "string", "enum", []Status{StatusInProgress, StatusEnded}),
		"actions":     jsonschema.Describe("The accepted player actions, alert actions included, in the order they applied.", "type", "array", "items", action),
		"checkpoints": jsonschema.Describe("The state hash at the end of every game day, up to tick.", "type", "array", "items", checkpoint),
	})
	if err != nil {
		return nil, err
	}
	o := jsonschema.New(
		"$schema", "https://json-schema.org/draft/2020-12/schema",
		"title", fmt.Sprintf("arch_gm save (%s, version %d)", Format, Version),
		"description", "Generated by archgm schema save from the engine's types; do not edit.",
	)
	o.Merge(top)
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(o); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// closedObject is the schema of struct type t, described by doc when it is
// not empty: its fields' schemas from props, by JSON name; an empty
// required list is written as null.
func closedObject(t reflect.Type, doc string, props map[string]*jsonschema.Obj) (*jsonschema.Obj, error) {
	return jsonschema.FieldObject("save", t, doc, props, jsonschema.RequiredNull)
}

// field is a struct field as JSON sees it.
type field struct {
	name      string
	typ       reflect.Type
	omitEmpty bool
}

// jsonFields are struct type t's fields, in order, by their JSON names.
func jsonFields(t reflect.Type) []field {
	fields := make([]field, 0, t.NumField())
	for i := range t.NumField() {
		f := t.Field(i)
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		fields = append(fields, field{name: name, typ: f.Type, omitEmpty: opts == "omitempty"})
	}
	return fields
}
