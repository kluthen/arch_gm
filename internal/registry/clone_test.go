package registry

import (
	"reflect"
	"testing"
)

// nested is an offer whose one effect holds every kind of value that reaches
// memory.
func nested() Offer {
	leaf := func() Block { return Block{"n": {Int: 1}} }
	return Offer{Effects: []EffectValue{{Kind: "k", Params: Block{"v": {
		Items:     []Value{{Items: []Value{{Int: 1}}}},
		Blocks:    []Block{leaf()},
		Record:    leaf(),
		Objective: &ObjectiveValue{Kind: "o", Params: leaf()},
		Effects:   []EffectValue{{Kind: "e", Params: leaf()}},
	}}}}}
}

// @test-link [[specification_sim_package_views]]
func TestAClonedOfferSharesNoMemory(t *testing.T) {
	o := nested()
	c := o.Clone()
	if !reflect.DeepEqual(c, o) {
		t.Fatalf("clone %+v", c)
	}
	v := c.Effects[0].Params["v"]
	v.Items[0].Items[0].Int = 2
	v.Blocks[0]["n"] = Value{}
	v.Record["n"] = Value{}
	v.Objective.Kind = "x"
	v.Objective.Params["n"] = Value{}
	v.Effects[0].Params["n"] = Value{}
	c.Effects[0].Params["v"] = Value{}
	c.Effects[0].Kind = "x"
	if !reflect.DeepEqual(o, nested()) {
		t.Fatalf("writing through the clone changed the offer: %+v", o)
	}
	if e := (Offer{}).Clone(); !reflect.DeepEqual(e, Offer{}) || Block(nil).Clone() != nil {
		t.Fatalf("an empty one cloned: %+v", e)
	}
}
