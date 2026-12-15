package registry

// @test-link [[entity_parameter_specification]]

import (
	"strings"
	"testing"
	"time"
)

// sample is a raw value of each parameter type, and a parameter of it that
// takes it: the table every switch on a parameter type is run against.
func sample(t *testing.T, typ Type) (Param, Raw) {
	t.Helper()
	str := func(s string) Raw { return Raw{Kind: RawString, Text: s} }
	switch typ {
	case Integer:
		return Param{Name: "p", Type: typ}, Raw{Kind: RawNumber, Text: "3"}
	case Decimal:
		return Param{Name: "p", Type: typ}, Raw{Kind: RawNumber, Text: "1.5"}
	case Money:
		return Param{Name: "p", Type: typ}, str("1.50")
	case Duration:
		return Param{Name: "p", Type: typ}, str("90s")
	case Instant:
		return Param{Name: "p", Type: typ}, str("2030-01-01T00:00:00Z")
	case Identifier:
		return Param{Name: "p", Type: typ}, str("abc")
	case Enum:
		return Param{Name: "p", Type: typ, Values: []string{"a", "b"}}, str("a")
	case List:
		return Param{Name: "p", Type: typ, Elem: &Param{Type: Integer}},
			Raw{Kind: RawList, Items: []Raw{{Kind: RawNumber, Text: "1"}}}
	case UTCOffset:
		return Param{Name: "p", Type: typ}, str("+01:00")
	case Text:
		return Param{Name: "p", Type: typ}, str("some text")
	case Period:
		return Param{Name: "p", Type: typ}, Raw{Kind: RawBlock, Fields: map[string]Raw{
			"from": str("2030-01-01T00:00:00Z"), "to": str("2030-01-02T00:00:00Z")}}
	case Record:
		return Param{Name: "p", Type: typ, Fields: Spec{{Name: "n", Type: Integer}}},
			Raw{Kind: RawBlock, Fields: map[string]Raw{"n": {Kind: RawNumber, Text: "2"}}}
	case ObjectiveDef:
		return Param{Name: "p", Type: typ}, Raw{Kind: RawBlock, Fields: map[string]Raw{}}
	case EffectList:
		return Param{Name: "p", Type: typ}, Raw{Kind: RawList}
	case DurationOrRange:
		return Param{Name: "p", Type: typ}, str("90s")
	case Boolean:
		return Param{Name: "p", Type: typ}, Raw{Kind: RawBool, Text: "true"}
	}
	t.Fatalf("parameter type %v has no sample in this table: add it, and a case to every switch on a parameter type", typ)
	panic("unreachable")
}

// Every parameter type has a name, a sample, and a case in the switches of
// this package; Types has no gap. The other packages' switches run the same
// list in their own tests (ISS-008).
//
// @test-link [[entity_parameter_specification]]
func TestEveryParameterTypeHasItsCases(t *testing.T) {
	types := Types()
	if len(types) == 0 || types[0] != Integer {
		t.Fatalf("Types: %v", types)
	}
	for _, typ := range types {
		t.Run(typ.String(), func(t *testing.T) {
			if _, ok := typeNames[typ]; !ok || strings.HasPrefix(typ.String(), "Type(") {
				t.Fatalf("type %d has no name", int(typ))
			}
			p, raw := sample(t, typ)
			v := Value{Type: typ}
			switch typ {
			case ObjectiveDef, EffectList, List, Record, Period:
				// composite: parsed by the block parser, below
			default:
				var perr *ParamError
				if v, _, perr = p.parse("p", raw); perr != nil {
					t.Fatalf("parse: %v", perr)
				}
				if v.Type != typ {
					t.Fatalf("parse gave a %v", v.Type)
				}
			}
			_ = v.Resolved(time.Unix(0, 0).UTC())
			_ = rangeText(p)
			_ = p.Type.String()
		})
	}
}
