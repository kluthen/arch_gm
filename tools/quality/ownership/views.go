package ownership

// The view check (spec D613, D638, D646): a method of a view type, a named type
// called View or ending in View, or one a "view" record of the table names,
// changes no state and hands none out. It
// writes no field and assigns through no pointer, itself or down any method or
// function of its own package it calls, and returns no pointer to the
// package's state, and no slice or map of it (a value holding one counts). The
// state is what the receiver and the package's variables reach; what is built
// in the call (slices.Clone, make, a literal, an append to nil) is not, so a
// refusal built for the caller may be a pointer.
//
// Its stated limits: a call through an interface or a function value, and a
// call into another package, are taken to write nothing and to return nothing
// of the state (slices.Clip and slices.Grow excepted, which return their
// argument's memory); and a value stored into an element or a field of a local
// is not followed.
//
// Each function is walked with the taint of what it is handed: bit taintState
// for what reaches the state, taintCaller for a pointer the caller handed in,
// which may be written through by no view either.

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

// viewHolder is a view violation's Holder.
const viewHolder = "view"

const (
	taintState uint8 = 1 << iota
	taintCaller
)

const (
	viewWrites       = "writes state"
	viewPointer      = "returns a pointer to the state"
	viewHandsOutSome = "returns a slice or map of the state"
)

// isView tells whether a named type of the package is a view type: by its name,
// or one of another package's by its name alone, or one the table names.
func (w *viewWalk) isView(obj *types.TypeName) bool {
	return strings.HasSuffix(obj.Name(), "View") || obj.Pkg() == w.pkg && w.named[obj.Name()]
}

// viewWalk is the view check of one package.
type viewWalk struct {
	info  *types.Info
	pkg   *types.Package
	named map[string]bool // the package's types the table holds to the rule
	decls map[*types.Func]*ast.FuncDecl
	memo  map[walkKey]*summary
}

type walkKey struct {
	fn    *types.Func
	masks string // the taint of the receiver, then of each parameter
}

// summary is what a walk of a function found: the taint of each result, and
// the writes to the state, down every call in its package.
type summary struct {
	results []uint8
	writes  []token.Pos
}

// views checks the package's view types' methods.
func (c *checker) views(dir string, files []*ast.File, info *types.Info, pkg *types.Package) {
	w := &viewWalk{info: info, pkg: pkg, named: c.namedViews(dir), decls: map[*types.Func]*ast.FuncDecl{}, memo: map[walkKey]*summary{}}
	var methods []*ast.FuncDecl
	for _, f := range files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			obj, _ := info.Defs[fn.Name].(*types.Func)
			if obj == nil {
				continue
			}
			w.decls[obj] = fn
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				if tn, ok := pkg.Scope().Lookup(recvName(fn.Recv.List[0].Type)).(*types.TypeName); ok && w.isView(tn) {
					methods = append(methods, fn)
				}
			}
		}
	}
	for _, fn := range methods {
		c.view(w, fn)
	}
}

// namedViews are the types of the package in dir that the table names.
func (c *checker) namedViews(dir string) map[string]bool {
	out := map[string]bool{}
	for _, k := range c.t.Views {
		if d, name, _ := strings.Cut(k, " "); d == dir {
			out[name] = true
		}
	}
	return out
}

// view checks one view method.
func (c *checker) view(w *viewWalk, fn *ast.FuncDecl) {
	obj := w.info.Defs[fn.Name].(*types.Func)
	sig := obj.Type().(*types.Signature)
	name := recvName(fn.Recv.List[0].Type) + "." + fn.Name.Name
	report := func(pos token.Pos, what string) {
		p := c.fset.Position(pos)
		rel, _ := filepath.Rel(c.root, p.Filename)
		v := Violation{Pos: fmt.Sprintf("%s:%d", filepath.ToSlash(rel), p.Line), Function: name, Field: what, Holder: viewHolder}
		c.add(v, v.Function+" "+v.Field)
	}
	masks := []uint8{taintState}
	for i := range sig.Params().Len() {
		m := uint8(0)
		if _, ok := sig.Params().At(i).Type().Underlying().(*types.Pointer); ok {
			m = taintCaller
		}
		masks = append(masks, m)
	}
	s := w.walk(obj, masks)
	for _, pos := range s.writes {
		report(pos, viewWrites)
	}
	for i := range sig.Results().Len() {
		t := sig.Results().At(i).Type()
		if i >= len(s.results) || s.results[i]&taintState == 0 || !w.holdsRef(t, nil) {
			continue
		}
		if _, ok := t.Underlying().(*types.Pointer); ok {
			report(fn.Pos(), viewPointer)
		} else {
			report(fn.Pos(), viewHandsOutSome)
		}
	}
}

// frame is one walk of a function's body.
type frame struct {
	w      *viewWalk
	locals map[types.Object]uint8
	out    *summary
	named  []types.Object // the named results
	writes map[token.Pos]bool
	grew   bool // a local's taint grew: walk again
}

// walk gives the summary of fn handed arguments of these taints; a function
// being walked (a recursion) counts as doing nothing more.
func (w *viewWalk) walk(fn *types.Func, masks []uint8) *summary {
	k := walkKey{fn, string(masks)}
	if s, ok := w.memo[k]; ok {
		return s
	}
	decl := w.decls[fn]
	sig := fn.Type().(*types.Signature)
	s := &summary{results: make([]uint8, sig.Results().Len())}
	w.memo[k] = s
	if decl == nil {
		return s
	}
	f := &frame{w: w, locals: map[types.Object]uint8{}, out: s, writes: map[token.Pos]bool{}}
	var params []*ast.Ident
	if decl.Recv != nil {
		params = append(params, fieldNames(decl.Recv)...)
	}
	params = append(params, fieldNames(decl.Type.Params)...)
	for i, id := range params {
		if obj := w.info.Defs[id]; obj != nil && i < len(masks) {
			f.locals[obj] = masks[i]
		}
	}
	if decl.Type.Results != nil {
		for _, id := range fieldNames(decl.Type.Results) {
			if id != nil {
				f.named = append(f.named, w.info.Defs[id])
			}
		}
	}
	for f.grew = true; f.grew; {
		f.grew = false
		f.body(decl.Body, false)
	}
	for pos := range f.writes {
		s.writes = append(s.writes, pos)
	}
	return s
}

// fieldNames are the names a field list declares, one entry per parameter, nil
// for an unnamed one.
func fieldNames(l *ast.FieldList) []*ast.Ident {
	var out []*ast.Ident
	for _, fld := range l.List {
		if len(fld.Names) == 0 {
			out = append(out, nil)
		}
		out = append(out, fld.Names...)
	}
	return out
}

// body walks the statements under n; inLit is set inside a function literal,
// whose returns are not the function's.
func (f *frame) body(n ast.Node, inLit bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			f.body(n.Body, true)
			return false
		case *ast.AssignStmt:
			f.assign(n.Lhs, n.Rhs, n.Tok != token.DEFINE)
		case *ast.ValueSpec:
			lhs := make([]ast.Expr, len(n.Names))
			for i, id := range n.Names {
				lhs[i] = id
			}
			f.assign(lhs, n.Values, false)
		case *ast.IncDecStmt:
			f.write(n.X)
		case *ast.RangeStmt:
			m := f.taint(n.X)
			for _, e := range []ast.Expr{n.Key, n.Value} {
				if e != nil {
					f.bind(e, m)
					if n.Tok == token.ASSIGN {
						f.write(e)
					}
				}
			}
		case *ast.ReturnStmt:
			if !inLit {
				f.ret(n)
			}
		case *ast.CallExpr:
			f.call(n)
		}
		return true
	})
}

// assign binds the right sides' taints to the left sides' variables and,
// unless it declares them, records what it writes.
func (f *frame) assign(lhs, rhs []ast.Expr, writes bool) {
	var taints []uint8
	switch {
	case len(rhs) == len(lhs):
		for _, r := range rhs {
			taints = append(taints, f.taint(r))
		}
	case len(rhs) == 1:
		if call, ok := ast.Unparen(rhs[0]).(*ast.CallExpr); ok {
			taints = f.call(call)
		}
		for m := f.taint(rhs[0]); len(taints) < len(lhs); {
			taints = append(taints, m)
		}
	}
	for i, l := range lhs {
		if writes {
			f.write(l)
		}
		if i < len(taints) {
			f.bind(l, taints[i])
		}
	}
}

// bind adds the taint to the variable e names, when its type can hold it.
func (f *frame) bind(e ast.Expr, m uint8) {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return
	}
	obj := f.w.info.Defs[id]
	if obj == nil {
		obj = f.w.info.Uses[id]
	}
	if obj == nil || m == 0 || !f.w.holdsRef(obj.Type(), nil) || f.locals[obj]|m == f.locals[obj] {
		return
	}
	f.locals[obj] |= m
	f.grew = true
}

// write records an assignment to e that reaches the state: through a tainted
// pointer, slice or map, or to a package variable. A write to a local value,
// a copy, is none.
func (f *frame) write(e ast.Expr) {
	if f.reaches(e) {
		f.writes[e.Pos()] = true
	}
}

func (f *frame) reaches(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return f.global(f.w.info.Uses[e])
	case *ast.StarExpr:
		return f.taint(e.X) != 0
	case *ast.SelectorExpr:
		if _, ok := f.w.info.Selections[e]; !ok {
			return f.global(f.w.info.Uses[e.Sel])
		}
		if f.isKind(e.X, func(t types.Type) bool { _, ok := t.(*types.Pointer); return ok }) {
			return f.taint(e.X) != 0
		}
		return f.reaches(e.X)
	case *ast.IndexExpr:
		if f.isKind(e.X, func(t types.Type) bool { _, ok := t.(*types.Array); return ok }) {
			return f.reaches(e.X)
		}
		return f.taint(e.X) != 0
	}
	return false
}

func (f *frame) isKind(e ast.Expr, is func(types.Type) bool) bool {
	t := f.w.info.TypeOf(e)
	return t != nil && is(t.Underlying())
}

// global tells a package-level variable.
func (f *frame) global(obj types.Object) bool {
	v, ok := obj.(*types.Var)
	return ok && !v.IsField() && v.Pkg() != nil && v.Parent() == v.Pkg().Scope()
}

// taint is what e reaches.
func (f *frame) taint(e ast.Expr) uint8 {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return f.variable(e)
	case *ast.SelectorExpr:
		if _, ok := f.w.info.Selections[e]; !ok {
			return f.variable(e.Sel)
		}
		return f.taint(e.X)
	case *ast.CompositeLit:
		return f.literal(e)
	case *ast.CallExpr:
		if r := f.call(e); len(r) > 0 {
			return r[0]
		}
		return 0
	default:
		if x := operand(e); x != nil {
			return f.taint(x)
		}
	}
	return 0
}

// operand is what an expression that reaches its operand's memory reads, nil
// for another expression.
func operand(e ast.Expr) ast.Expr {
	switch e := e.(type) {
	case *ast.IndexExpr:
		return e.X
	case *ast.SliceExpr:
		return e.X
	case *ast.StarExpr:
		return e.X
	case *ast.UnaryExpr:
		return e.X
	case *ast.TypeAssertExpr:
		return e.X
	}
	return nil
}

// variable is what the variable id names reaches.
func (f *frame) variable(id *ast.Ident) uint8 {
	obj := f.w.info.Uses[id]
	if obj == nil {
		obj = f.w.info.Defs[id]
	}
	if f.global(obj) {
		return taintState
	}
	return f.locals[obj]
}

// literal is what a composite literal's elements reach.
func (f *frame) literal(e *ast.CompositeLit) uint8 {
	var m uint8
	for _, el := range e.Elts {
		if kv, ok := el.(*ast.KeyValueExpr); ok {
			el = kv.Value
		}
		m |= f.held(el)
	}
	return m
}

// held is e's taint when a copy of e still reaches it, 0 for a plain value.
func (f *frame) held(e ast.Expr) uint8 {
	if t := f.w.info.TypeOf(e); t == nil || !f.w.holdsRef(t, nil) {
		return 0
	}
	return f.taint(e)
}

// call walks a call into its package and gives its results' taints.
func (f *frame) call(e *ast.CallExpr) []uint8 {
	info := f.w.info
	if tv, ok := info.Types[e.Fun]; ok && tv.IsType() && len(e.Args) == 1 {
		return []uint8{f.taint(e.Args[0])}
	}
	id, recv := f.callee(e.Fun)
	if id == nil {
		return nil
	}
	switch obj := info.Uses[id].(type) {
	case *types.Builtin:
		return f.builtin(obj.Name(), e.Args)
	case *types.Func:
		if obj = obj.Origin(); obj.Pkg() != f.w.pkg {
			return f.foreign(obj, e.Args)
		}
		return f.into(obj, recv, e.Args)
	}
	return nil
}

// callee is the name a call's function expression calls, nil for a function
// value's, and a method call's receiver.
func (f *frame) callee(fun ast.Expr) (id *ast.Ident, recv ast.Expr) {
	fun = ast.Unparen(fun)
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ix.X
	}
	switch fn := fun.(type) {
	case *ast.Ident:
		return fn, nil
	case *ast.SelectorExpr:
		if s, ok := f.w.info.Selections[fn]; ok && s.Kind() == types.MethodVal {
			recv = fn.X
		}
		return fn.Sel, recv
	}
	return nil, nil
}

// into walks a function of the package with what the call hands it, keeps
// what it writes and gives its results' taints.
func (f *frame) into(fn *types.Func, recv ast.Expr, args []ast.Expr) []uint8 {
	var masks []uint8
	if fn.Type().(*types.Signature).Recv() != nil {
		m := uint8(0)
		if recv != nil {
			m = f.taint(recv)
		}
		masks = append(masks, m)
	}
	for _, a := range args {
		masks = append(masks, f.held(a))
	}
	s := f.w.walk(fn, masks)
	for _, pos := range s.writes {
		f.writes[pos] = true
	}
	return s.results
}

func (f *frame) builtin(name string, args []ast.Expr) []uint8 {
	switch name {
	case "append":
		m := f.taint(args[0])
		for _, a := range args[1:] {
			if t := f.w.info.TypeOf(a); t != nil {
				if s, ok := t.Underlying().(*types.Slice); ok && !f.w.holdsRef(s.Elem(), nil) {
					continue // spread elements are copied
				}
			}
			m |= f.held(a)
		}
		return []uint8{m}
	case "delete", "clear", "copy":
		if f.taint(args[0]) != 0 {
			f.writes[args[0].Pos()] = true
		}
	}
	return nil
}

// What the functions of slices and sort that reach their first argument's
// memory do with it: give it back, or edit it in place.
var (
	aliasing = map[string]bool{"slices.Clip": true, "slices.Grow": true}
	editing  = map[string]bool{
		"slices.Sort": true, "slices.SortFunc": true, "slices.SortStableFunc": true, "slices.Reverse": true,
		"slices.Delete": true, "slices.DeleteFunc": true, "slices.Insert": true, "slices.Compact": true,
		"sort.Sort": true, "sort.Stable": true, "sort.Slice": true, "sort.SliceStable": true,
		"sort.Ints": true, "sort.Strings": true, "sort.Float64s": true,
	}
)

// foreign is a call into another package: it sorts or edits a slice it is
// handed in place, or returns that slice's memory, only as these do.
func (f *frame) foreign(fn *types.Func, args []ast.Expr) []uint8 {
	if fn.Pkg() == nil || len(args) == 0 {
		return nil
	}
	switch name := fn.Pkg().Path() + "." + fn.Name(); {
	case aliasing[name]:
		return []uint8{f.taint(args[0])}
	case editing[name] && f.taint(args[0]) != 0:
		f.writes[args[0].Pos()] = true
	}
	return nil
}

// ret adds a return's taints to the function's results.
func (f *frame) ret(n *ast.ReturnStmt) {
	var taints []uint8
	switch {
	case len(n.Results) == 0:
		for _, obj := range f.named {
			taints = append(taints, f.locals[obj])
		}
	case len(n.Results) == 1 && len(f.out.results) > 1:
		if call, ok := ast.Unparen(n.Results[0]).(*ast.CallExpr); ok {
			taints = f.call(call)
		}
	default:
		for _, r := range n.Results {
			taints = append(taints, f.held(r))
		}
	}
	for i, m := range taints {
		if i < len(f.out.results) && f.out.results[i]|m != f.out.results[i] {
			f.out.results[i] |= m
			f.grew = true
		}
	}
}

// holdsRef tells whether a copy of a value of type t still reaches memory: a
// pointer, slice, map or channel, or a struct or array holding one. A view is
// none (its unexported pointer is what makes it a view), and a struct of
// another package is seen through its exported fields alone.
func (w *viewWalk) holdsRef(t types.Type, seen map[*types.Named]bool) bool {
	foreign := false
	if n, ok := types.Unalias(t).(*types.Named); ok {
		if w.isView(n.Obj()) && n.NumMethods() > 0 {
			return false
		}
		if seen[n] {
			return false
		}
		if seen == nil {
			seen = map[*types.Named]bool{}
		}
		seen[n] = true
		foreign = n.Obj().Pkg() != w.pkg
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map, *types.Chan:
		return true
	case *types.Array:
		return w.holdsRef(u.Elem(), seen)
	case *types.Struct:
		for i := range u.NumFields() {
			if fld := u.Field(i); (!foreign || fld.Exported()) && w.holdsRef(fld.Type(), seen) {
				return true
			}
		}
	}
	return false
}
