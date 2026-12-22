// Package view is the view check's fixture: each planted fault, and beside them
// what a view may do.
package view

import "slices"

var seen []int

type item struct{ tags []string }

type state struct {
	n     int
	p     *int
	list  []item
	ids   []int
	byID  map[string]int
	arr   [2]int
	inner *item
}

func (s *state) bump() { s.n++ }

func (s *state) deeper() { s.bump() }

func (s *state) all() []int { return s.ids }

func (s *state) clone() []int { return slices.Clone(s.ids) }

// View is the fixture's view.
type View struct{ s *state }

// Reads is held to the view rule by the table's view record, its name not
// ending in View; Writer, which the table does not name, is not held.
type Reads struct{ s *state }

// Writer writes by design.
type Writer struct{ s *state }

// Writes is a planted fault in a type the record names.
func (r Reads) Writes() { r.s.n = 1 }

// Held returns a view type the record names, which hands nothing out.
func (v View) Held() Reads { return Reads{v.s} }

// Records writes, in a type held to nothing.
func (w Writer) Records() { w.s.n = 1 }

// ItemView is a value view.
type ItemView struct{ i *item }

// Tags counts the item's tags.
func (v ItemView) Tags() int { return len(v.i.tags) }

// The planted faults.

func (v View) WritesField()         { v.s.n = 1 }
func (v View) AssignsPointer()      { *v.s.p = 2 }
func (v View) WritesMap()           { delete(v.s.byID, "x") }
func (v View) WritesThroughCall()   { v.s.deeper() }
func (v View) WritesPackage()       { seen = nil }
func (v View) WritesCaller(p *int)  { *p = 1 }
func (v View) SortsState()          { slices.Sort(v.s.ids) }
func (v View) ReturnsPointer() *int { return v.s.p }
func (v View) ReturnsSlice() []int  { return v.s.ids }
func (v View) ReturnsMap() map[string]int {
	m := v.s.byID
	return m
}
func (v View) ReturnsThroughCall() []int { return v.s.all() }
func (v View) ReturnsElement() item      { return v.s.list[0] }
func (v View) ReturnsClipped() []int     { return slices.Clip(v.s.ids[1:]) }
func (v View) ReturnsItems() []item      { return append([]item(nil), v.s.list...) }

// What a view may do.

func (v View) Count() int           { return v.s.n + len(v.s.ids) }
func (v View) Cloned() []int        { return slices.Clone(v.s.ids) }
func (v View) ClonedByCall() []int  { return v.s.clone() }
func (v View) Appended() []int      { return append([]int(nil), v.s.ids...) }
func (v View) Array() [2]int        { return v.s.arr }
func (v View) Item() ItemView       { return ItemView{v.s.inner} }
func (v View) Fill(dst []int) []int { return append(dst, v.s.n) }

// LocalCopy writes a copy of the state.
func (v View) LocalCopy() int {
	a := v.s.arr
	a[0] = 1
	c := *v.s
	c.n = 3
	return a[0] + c.n
}

// Built builds what it returns.
func (v View) Refusal() *item { return &item{} }
func (v View) Built() []item {
	out := make([]item, len(v.s.list))
	for i, it := range v.s.list {
		out[i] = item{tags: slices.Clone(it.tags)}
	}
	return out
}
