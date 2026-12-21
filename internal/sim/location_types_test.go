package sim

// @test-link [[entity_parameter_specification]]

import (
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// An arrival action's parameters are encoded by their text: every
// parameter type is either one the encoder writes (an integer, a word, a
// text, a Boolean) or one it refuses by panic, and a type added to
// registry.Types without a ruling here fails (ISS-008).
func TestEncodeActionParamsEveryParameterType(t *testing.T) {
	written := map[registry.Type]registry.Value{
		registry.Integer:    {Type: registry.Integer, Int: 3},
		registry.Identifier: {Type: registry.Identifier, Text: "abc"},
		registry.Enum:       {Type: registry.Enum, Text: "a"},
		registry.Text:       {Type: registry.Text, Text: "some text"},
		registry.Boolean:    {Type: registry.Boolean, Bool: true},
	}
	refused := map[registry.Type]registry.Value{
		registry.Decimal:         {Type: registry.Decimal, Decimal: 1.5},
		registry.Money:           {Type: registry.Money, Money: 1},
		registry.Duration:        {Type: registry.Duration, Duration: time.Second},
		registry.Instant:         {Type: registry.Instant},
		registry.List:            {Type: registry.List},
		registry.UTCOffset:       {Type: registry.UTCOffset},
		registry.Period:          {Type: registry.Period},
		registry.Record:          {Type: registry.Record},
		registry.ObjectiveDef:    {Type: registry.ObjectiveDef},
		registry.EffectList:      {Type: registry.EffectList},
		registry.DurationOrRange: {Type: registry.DurationOrRange},
	}
	g, _ := handsGame(t)
	for _, typ := range registry.Types() {
		name := "probe_" + typ.String()
		err := g.set.Actions.Register(registry.Entry[registry.Action]{
			Name: name, Params: registry.Spec{{Name: "x", Type: typ}}, Impl: handsAction{},
		})
		if err != nil {
			t.Fatal(err)
		}
		if v, ok := written[typ]; ok {
			e := &encoder{}
			g.hardware.Player().EncodeActionParams(e, name, registry.Block{"x": v})
			if len(e.Bytes()) == 0 {
				t.Errorf("%v: nothing written", typ)
			}
			continue
		}
		v, ok := refused[typ]
		if !ok {
			t.Fatalf("parameter type %v has no ruling here: write it, or refuse it, in encodeActionParams", typ)
		}
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%v: expected a refusal", typ)
				}
			}()
			g.hardware.Player().EncodeActionParams(&encoder{}, name, registry.Block{"x": v})
		}()
	}
}
