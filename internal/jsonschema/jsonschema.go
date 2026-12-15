// Package jsonschema builds the JSON Schemas (draft 2020-12) the engine
// generates: an object that keeps its keys in the order they were set, the
// reflection walker that derives a schema from a Go type, the closed object
// driven by a type's fields, and the notice kinds' alternatives. It holds
// what the five generators share; each keeps only its own documents.
package jsonschema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// Obj is a JSON object that keeps its keys in the order they were set.
type Obj struct {
	keys []string
	vals map[string]any
}

// New is an object of the key, value pairs kv, in order.
func New(kv ...any) *Obj {
	o := &Obj{vals: map[string]any{}}
	for i := 0; i+1 < len(kv); i += 2 {
		o.Set(kv[i].(string), kv[i+1])
	}
	return o
}

// Set sets key k to v: a new key goes last, an existing one keeps its place.
func (o *Obj) Set(k string, v any) *Obj {
	if _, ok := o.vals[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.vals[k] = v
	return o
}

// Get is the value of key k, nil when it is not set.
func (o *Obj) Get(k string) any { return o.vals[k] }

// Len is the number of keys.
func (o *Obj) Len() int { return len(o.keys) }

// Merge sets each of src's keys, in its order, and returns o.
func (o *Obj) Merge(src *Obj) *Obj {
	for _, k := range src.keys {
		o.Set(k, src.vals[k])
	}
	return o
}

// MarshalJSON writes the keys in order, without escaping HTML.
func (o *Obj) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return nil, err
		}
		b.Write(kb)
		b.WriteByte(':')
		var vb bytes.Buffer
		enc := json.NewEncoder(&vb)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(o.vals[k]); err != nil {
			return nil, err
		}
		b.Write(bytes.TrimSuffix(vb.Bytes(), []byte("\n")))
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// Describe is an object whose first key is description, then kv.
func Describe(doc string, kv ...any) *Obj {
	return New(append([]any{"description", doc}, kv...)...)
}

var rawMessage = reflect.TypeFor[json.RawMessage]()

// Walker derives schemas from Go types, field by field, each described and
// optionally overridden.
type Walker struct {
	// Pkg names the generator in errors.
	Pkg string
	// Docs holds each field's description by "type.name" key; a field
	// without one is an error.
	Docs map[string]string
	// Overrides holds, by the same keys, the key, value pairs written
	// instead of the schema derived from the field's type.
	Overrides map[string][]any
	// Optional holds the keys of fields that are not required though not
	// omitted when empty.
	Optional map[string]bool
	// Used collects the keys of the descriptions and overrides read.
	Used map[string]bool
	// SkipDash leaves out fields tagged "-".
	SkipDash bool
	// RequiredNull writes the required list of an object with no required
	// field as null; false writes it as [].
	RequiredNull bool
	// Before and After, when set, give the key, value pairs a struct's
	// object takes before and after its additionalProperties.
	Before, After func(t reflect.Type) []any
}

// scalarTypes is the JSON type of each scalar Go kind.
var scalarTypes = map[reflect.Kind]string{
	reflect.String:  "string",
	reflect.Int:     "integer",
	reflect.Int64:   "integer",
	reflect.Float64: "number",
	reflect.Bool:    "boolean",
}

// SchemaOf is Go type t's schema; a pointer admits null unless omitted
// when empty.
func (w *Walker) SchemaOf(t reflect.Type, omitEmpty bool) (*Obj, error) {
	switch {
	case t == rawMessage:
		return New(), nil
	case t.Kind() == reflect.Pointer:
		o, err := w.SchemaOf(t.Elem(), false)
		if err != nil || omitEmpty {
			return o, err
		}
		return o.Set("type", []string{o.Get("type").(string), "null"}), nil
	case t.Kind() == reflect.Struct:
		return w.ClosedObject(t)
	case t.Kind() == reflect.Slice:
		items, err := w.SchemaOf(t.Elem(), false)
		if err != nil {
			return nil, err
		}
		return New("type", "array", "items", items), nil
	case t.Kind() == reflect.Map && t.Key().Kind() == reflect.String:
		values, err := w.SchemaOf(t.Elem(), false)
		if err != nil {
			return nil, err
		}
		return New("type", "object", "additionalProperties", values), nil
	}
	if jt, ok := scalarTypes[t.Kind()]; ok {
		return New("type", jt), nil
	}
	return nil, fmt.Errorf("%s: schema: no schema for type %v", w.Pkg, t)
}

// ClosedObject is struct type t's schema: its JSON fields, embedded
// structs' included, in order, each described; every field required
// unless omitted when empty or optional; no other property.
func (w *Walker) ClosedObject(t reflect.Type) (*Obj, error) {
	properties := New()
	var required []string
	if err := w.addFields(t, properties, &required); err != nil {
		return nil, err
	}
	o := New("type", "object", "properties", properties, "required", requiredList(required, w.RequiredNull))
	o.setPairs(w.Before, t)
	o.Set("additionalProperties", false)
	o.setPairs(w.After, t)
	return o, nil
}

func (o *Obj) setPairs(f func(reflect.Type) []any, t reflect.Type) {
	if f == nil {
		return
	}
	kv := f(t)
	for i := 0; i+1 < len(kv); i += 2 {
		o.Set(kv[i].(string), kv[i+1])
	}
}

func requiredList(required []string, null bool) []string {
	if required == nil && !null {
		return []string{}
	}
	return required
}

func (w *Walker) addFields(t reflect.Type, properties *Obj, required *[]string) error {
	for i := range t.NumField() {
		f := t.Field(i)
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		if w.SkipDash && name == "-" {
			continue // written by the type's own MarshalJSON
		}
		if f.Anonymous && name == "" {
			if err := w.addFields(f.Type, properties, required); err != nil {
				return err
			}
			continue
		}
		key := t.String() + "." + name
		w.Used[key] = true
		doc, ok := w.Docs[key]
		if !ok {
			return fmt.Errorf("%s: schema: %s has no description", w.Pkg, key)
		}
		omitEmpty := opts == "omitempty"
		p := Describe(doc)
		if kv, ok := w.Overrides[key]; ok {
			for j := 0; j+1 < len(kv); j += 2 {
				p.Set(kv[j].(string), kv[j+1])
			}
		} else {
			s, err := w.SchemaOf(f.Type, omitEmpty)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			p.Merge(s)
		}
		properties.Set(name, p)
		if !omitEmpty && !w.Optional[key] {
			*required = append(*required, name)
		}
	}
	return nil
}

// FieldObject is the schema of struct type t, described by doc when it is
// not empty: its fields' schemas from props, by JSON name, in the type's
// order; every field required but those omitted when empty; no other
// property. A field without a schema, or a schema naming no field, is an
// error. pkg names the generator in errors; RequiredNull writes an empty
// required list as null instead of [].
func FieldObject(pkg string, t reflect.Type, doc string, props map[string]*Obj, opts ...Option) (*Obj, error) {
	requiredNull := slices.Contains(opts, RequiredNull)
	properties := New()
	var required []string
	for i := range t.NumField() {
		name, opts, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		p, ok := props[name]
		if !ok {
			return nil, fmt.Errorf("%s: schema: %s.%s has no schema", pkg, t.Name(), name)
		}
		properties.Set(name, p)
		if opts != "omitempty" {
			required = append(required, name)
		}
	}
	if properties.Len() != len(props) {
		return nil, fmt.Errorf("%s: schema: %s has schemas for fields it does not have", pkg, t.Name())
	}
	o := New()
	if doc != "" {
		o.Set("description", doc)
	}
	return o.Set("type", "object").Set("properties", properties).
		Set("required", requiredList(required, requiredNull)).Set("additionalProperties", false), nil
}

// Alternative is one alternative of a oneOf: a name and the names of its
// fields, in their order: Fields first, then any of Optional; or, when
// Variant is set, exactly Variant. It owns no domain type.
type Alternative struct {
	Name     string
	Fields   []string
	Optional []string
	Variant  []string
}

// Option changes how FieldObject writes an object.
type Option int

// RequiredNull writes an empty required list as null.
const RequiredNull Option = iota + 1

// KindNames are the alternatives' names, in order.
func KindNames(kinds []Alternative) []string {
	out := make([]string, 0, len(kinds))
	for _, k := range kinds {
		out = append(out, k.Name)
	}
	return out
}

// NoticeAlternatives are a notice's alternatives, one per kind: its
// fields' names, in their order.
func NoticeAlternatives(kinds []Alternative) []any {
	out := make([]any, 0, len(kinds))
	for _, k := range kinds {
		fields := fieldList(k.Fields, k.Optional)
		if k.Variant != nil {
			fields = New("anyOf", []any{fields, fieldList(k.Variant, nil)})
		}
		out = append(out, New("description", k.Name+": its fields, in order.",
			"properties", New("kind", New("const", k.Name), "fields", fields)))
	}
	return out
}

// fieldList is a notice's fields' schema: names, in their order, then any
// of optional.
func fieldList(names, optional []string) *Obj {
	prefix := make([]any, 0, len(names))
	for _, f := range names {
		prefix = append(prefix, New("properties", New("name", New("const", f))))
	}
	fields := New("prefixItems", prefix)
	if len(optional) > 0 {
		fields.Set("items", New("properties", New("name", New("enum", optional))))
	} else {
		fields.Set("items", false)
	}
	return fields.Set("minItems", len(names)).Set("maxItems", len(names)+len(optional))
}
