package durability

// A white-box test of the transfers alone, no game: it moves with durability's
// package in chunk 20b.

import (
	"slices"
	"testing"
)

// Transfers are visited by start tick, policy id, target order and
// sequence number, whatever the order they were saved in.
//
// @test-link [[specification_sim_transfers]]
func TestTransfersVisitingOrder(t *testing.T) {
	xs := []transfer{{seq: 5, policy: "b", start: 3}, {seq: 4, policy: "a", leg: 1, start: 3}, {seq: 3, policy: "a", start: 3},
		{seq: 9, policy: "z", start: 1}}
	slices.SortFunc(xs, visitOrder)
	var got []int64
	for _, x := range xs {
		got = append(got, x.seq)
	}
	if !slices.Equal(got, []int64{9, 3, 4, 5}) {
		t.Errorf("visited %v; want 9, 3, 4, 5", got)
	}
}
