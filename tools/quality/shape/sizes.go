package main

// The size budget's measures (specs/versions/v0.6/design.md §5.1): each Go
// package's functions and lines, and the figures of sim.Game. shape only
// measures them; tools/quality/sizes.mjs holds them to
// tools/quality/package-sizes.txt.

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/kluthen/arch_gm/tools/quality/ownership"
)

// The coordinator the figures of the game are about.
const (
	gameDir  = "internal/sim"
	gameType = "Game"
)

// PackageSize is a package directory's size, tests and generated files out.
type PackageSize struct {
	Dir string `json:"dir"`
	// Functions counts the declared methods and free functions together.
	Functions int `json:"functions"`
	Lines     int `json:"lines"`
	// Largest names the type with the most methods, or without one the
	// longest file.
	Largest string `json:"largest"`
}

// Sizes is what the size budget is checked on.
type Sizes struct {
	// Roots are the directories measured, and Files every code file seen
	// under them, the generated ones included: a committed one outside
	// either is unmeasured.
	Roots    []string      `json:"roots"`
	Files    []string      `json:"files"`
	Packages []PackageSize `json:"packages"`
	Game     *GameSize     `json:"game,omitempty"`
}

// packageTally gathers one package's size.
type packageTally struct {
	functions, lines int
	file             string
	fileLines        int
	methods          map[string]int
}

type tallies map[string]*packageTally

func (t tallies) add(file string, lines int, af *ast.File) {
	dir := filepath.ToSlash(filepath.Dir(file))
	p := t[dir]
	if p == nil {
		p = &packageTally{methods: map[string]int{}}
		t[dir] = p
	}
	p.lines += lines
	if lines > p.fileLines {
		p.file, p.fileLines = filepath.Base(file), lines
	}
	for _, d := range af.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			p.functions++
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				p.methods[recvType(fn.Recv.List[0].Type)]++
			}
		}
	}
}

func (p *packageTally) largest() string {
	name, n := "", 0
	for t, m := range p.methods {
		if m > n || m == n && t < name {
			name, n = t, m
		}
	}
	if n > 0 {
		return fmt.Sprintf("%s, %d methods", name, n)
	}
	return fmt.Sprintf("%s, %d lines", p.file, p.fileLines)
}

func (t tallies) sizes() []PackageSize {
	out := []PackageSize{}
	for dir, p := range t {
		out = append(out, PackageSize{Dir: dir, Functions: p.functions, Lines: p.lines, Largest: p.largest()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Dir < out[j].Dir })
	return out
}

// GameSize holds sim.Game's figures. The last is planned at none.
type GameSize struct {
	OwnMethods int `json:"own_methods"`
	Fields     int `json:"fields"`
	// FieldsOpened counts an embedded group's fields in its place; a view, or
	// a group of views alone, stays one field (its methods are ViewMethods).
	FieldsOpened int `json:"fields_opened"`
	// ViewMethods are the methods got by embedding the read-only views.
	ViewMethods int `json:"view_methods"`
	// Handed counts the functions and literals that take the whole game.
	Handed int `json:"handed_the_game"`
	// HolderMethods are the methods on the other types that hold the game.
	HolderMethods int `json:"holder_methods"`
	// OtherEmbedded are the methods got by embedding anything else.
	OtherEmbedded []string `json:"other_embedded"`
}

// gamePackage is the type-checked package of the game.
type gamePackage struct {
	dir   string
	files []*ast.File
	info  *types.Info
	pkg   *types.Package
	game  *types.Named
}

// MeasureGame type-checks the package in dir and measures its type name. A
// read-only view, as the ownership check holds it, is a type called View or
// ending in View in that package or under it, or one of views ("pkgdir
// Type", the table's "view" records).
func MeasureGame(dir, name string, views []string) (*GameSize, error) {
	p, err := loadGame(dir, name)
	if err != nil {
		return nil, err
	}
	st, ok := p.game.Underlying().(*types.Struct)
	if !ok {
		return nil, fmt.Errorf("%s.%s is not a struct", dir, name)
	}
	g := &GameSize{
		OwnMethods:    p.game.NumMethods(),
		Fields:        st.NumFields(),
		FieldsOpened:  p.opened(st, views),
		Handed:        p.handed(),
		HolderMethods: p.holderMethods(),
		OtherEmbedded: []string{},
	}
	p.embedded(g, views)
	return g, nil
}

func loadGame(dir, name string) (*gamePackage, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	p := &gamePackage{dir: filepath.ToSlash(dir), info: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}}
	for _, n := range names {
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, n, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		p.files = append(p.files, f)
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	if p.pkg, err = conf.Check(p.dir, fset, p.files, p.info); err != nil {
		return nil, fmt.Errorf("type-checking %s: %w", dir, err)
	}
	obj, ok := p.pkg.Scope().Lookup(name).(*types.TypeName)
	if ok {
		p.game, ok = obj.Type().(*types.Named)
	}
	if !ok {
		return nil, fmt.Errorf("%s declares no type %s", dir, name)
	}
	return p, nil
}

// deref is the type behind an alias and one pointer.
func deref(t types.Type) types.Type {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		return types.Unalias(p.Elem())
	}
	return t
}

// isGame tells whether t is the game, or a pointer to it.
func (p *gamePackage) isGame(t types.Type) bool { return t != nil && types.Identical(deref(t), p.game) }

// opened counts a struct's fields, an embedded group's in its place.
func (p *gamePackage) opened(st *types.Struct, views []string) int {
	n := 0
	for i := range st.NumFields() {
		f := st.Field(i)
		t := deref(f.Type())
		if in, ok := t.Underlying().(*types.Struct); ok && f.Embedded() && !p.isView(t, views) && !p.onlyViews(in, views) {
			n += p.opened(in, views)
			continue
		}
		n++
	}
	return n
}

// onlyViews tells whether a struct holds nothing but embedded read-only views,
// itself or through such groups.
func (p *gamePackage) onlyViews(st *types.Struct, views []string) bool {
	for i := range st.NumFields() {
		f := st.Field(i)
		t := deref(f.Type())
		if !f.Embedded() {
			return false
		}
		if p.isView(t, views) {
			continue
		}
		if in, ok := t.Underlying().(*types.Struct); !ok || !p.onlyViews(in, views) {
			return false
		}
	}
	return st.NumFields() > 0
}

// handed counts the functions and function literals with a parameter that is
// the game, a method's receiver apart.
func (p *gamePackage) handed() int {
	n := 0
	for _, f := range p.files {
		ast.Inspect(f, func(node ast.Node) bool {
			var sig *ast.FuncType
			switch fn := node.(type) {
			case *ast.FuncDecl:
				sig = fn.Type
			case *ast.FuncLit:
				sig = fn.Type
			default:
				return true
			}
			if slices.ContainsFunc(sig.Params.List, func(a *ast.Field) bool {
				t := a.Type
				if v, ok := t.(*ast.Ellipsis); ok {
					t = v.Elt
				}
				return p.isGame(p.info.Types[t].Type)
			}) {
				n++
			}
			return true
		})
	}
	return n
}

// holds tells whether a value of t has the game in it: the game itself, or
// through pointers, structs, slices, arrays, channels and maps.
func (p *gamePackage) holds(t types.Type, seen map[types.Type]bool) bool {
	if p.isGame(t) {
		return true
	}
	if seen[t] {
		return false
	}
	seen[t] = true
	switch u := t.Underlying().(type) {
	case *types.Struct:
		for i := range u.NumFields() {
			if p.holds(u.Field(i).Type(), seen) {
				return true
			}
		}
	case *types.Map:
		return p.holds(u.Key(), seen) || p.holds(u.Elem(), seen)
	case interface{ Elem() types.Type }:
		return p.holds(u.Elem(), seen)
	}
	return false
}

// holderMethods counts the methods of the package's other types that hold the
// game, or are declared over its struct.
func (p *gamePackage) holderMethods() int {
	n := 0
	for _, name := range p.pkg.Scope().Names() {
		obj, ok := p.pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok || obj.IsAlias() {
			continue
		}
		named, ok := obj.Type().(*types.Named)
		if !ok || named == p.game {
			continue
		}
		if u := named.Underlying(); u == p.game.Underlying() || p.holds(u, map[types.Type]bool{}) {
			n += named.NumMethods()
		}
	}
	return n
}

// embedded sorts the methods the game gets by embedding into those of the
// read-only views and the others.
func (p *gamePackage) embedded(g *GameSize, views []string) {
	set := types.NewMethodSet(types.NewPointer(p.game))
	for i := range set.Len() {
		sel := set.At(i)
		if len(sel.Index()) == 1 {
			continue
		}
		recv := deref(sel.Obj().(*types.Func).Signature().Recv().Type())
		if p.isView(recv, views) {
			g.ViewMethods++
			continue
		}
		from := types.TypeString(recv, func(q *types.Package) string { return q.Name() })
		g.OtherEmbedded = append(g.OtherEmbedded, from+"."+sel.Obj().Name())
	}
}

func (p *gamePackage) isView(t types.Type, views []string) bool {
	named, ok := t.(*types.Named)
	if !ok || types.IsInterface(named) {
		return false
	}
	obj := named.Obj()
	dir := obj.Pkg().Path()
	// An imported package's path holds the module's; the views are named by
	// their directory.
	if i := strings.Index(dir, "/"+p.dir+"/"); i >= 0 {
		dir = dir[i+1:]
	}
	if slices.Contains(views, dir+" "+obj.Name()) {
		return true
	}
	return strings.HasSuffix(obj.Name(), "View") && (dir == p.dir || strings.HasPrefix(dir, p.dir+"/"))
}

// measureSimGame fills the report's figures of the game, the views the
// ownership table names among them.
func measureSimGame(r *Report, table string) error {
	t, err := ownership.LoadTable(table)
	if err != nil {
		return err
	}
	r.Sizes.Game, err = MeasureGame(gameDir, gameType, t.Views)
	return err
}
