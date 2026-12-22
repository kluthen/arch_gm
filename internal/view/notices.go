package view

import (
	"github.com/kluthen/arch_gm/internal/jsonschema"
	"github.com/kluthen/arch_gm/internal/registry"
)

// NoticeKind is a notice kind and the names of its fields, in their
// order: Fields always come first, then any of Optional, in its order; or,
// when Variant is set, exactly Variant. The schema builder states it.
// @spec-link [[rule_notice_kinds]]
type NoticeKind struct {
	Kind     string
	Fields   []string
	Optional []string
	Variant  []string
}

// NoticeKindsOf are the notice kinds the engine emits, in the order of the
// registry's catalogue, each with its field names (entity_notice): the
// closed list the API and stream schemas state, which grows only by
// addition. The fields are declared on the registry's entries.
// @spec-link [[entity_notice]]
// @spec-link [[rule_notice_kinds]]
func NoticeKindsOf(set *registry.Set) []NoticeKind {
	entries := set.NoticeKinds.Registered()
	out := make([]NoticeKind, 0, len(entries))
	for _, e := range entries {
		out = append(out, NoticeKind{Kind: e.Name, Fields: e.Impl.Fields, Optional: e.Impl.Optional, Variant: e.Impl.Variant})
	}
	return out
}

// NoticeAlternatives are the set's notice kinds as the schema builder's
// alternatives, for the API and stream schemas.
func NoticeAlternatives(set *registry.Set) []jsonschema.Alternative {
	kinds := NoticeKindsOf(set)
	out := make([]jsonschema.Alternative, 0, len(kinds))
	for _, k := range kinds {
		out = append(out, jsonschema.Alternative{Name: k.Kind, Fields: k.Fields, Optional: k.Optional, Variant: k.Variant})
	}
	return out
}
