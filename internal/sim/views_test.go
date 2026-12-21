package sim

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// promoted are what the embedding of the views may not do, in the package's
// Game: two views declaring one exported name (the compiler reports it only
// where the name is used, and a method set drops it in silence), and a view's
// name hidden by a shallower declaration of Game, of another of Game's
// embedded structs, or by one of its fields, other than the names allowed.
func promoted(game *types.Named, views string, allowed ...string) []string {
	declared := map[string][]string{} // the view types declaring each name
	var walk func(t types.Type)
	walk = func(t types.Type) {
		n, _ := types.Unalias(t).(*types.Named)
		if n != nil {
			for i := range n.NumMethods() {
				if m := n.Method(i); m.Exported() {
					declared[m.Name()] = append(declared[m.Name()], types.TypeString(n, func(p *types.Package) string { return p.Name() }))
				}
			}
		}
		if s, ok := t.Underlying().(*types.Struct); ok {
			for i := range s.NumFields() {
				if f := s.Field(i); f.Embedded() {
					walk(f.Type())
				}
			}
		}
	}
	shallow := map[string]bool{}
	for i := range game.NumMethods() {
		shallow[game.Method(i).Name()] = true
	}
	st := game.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		f := st.Field(i)
		shallow[f.Name()] = true
		if !f.Embedded() {
			continue
		}
		if f.Name() == views {
			walk(f.Type())
			continue
		}
		if s, ok := f.Type().Underlying().(*types.Struct); ok {
			for j := range s.NumFields() {
				shallow[s.Field(j).Name()] = true
			}
		}
		if n, ok := f.Type().(*types.Named); ok {
			for j := range n.NumMethods() {
				shallow[n.Method(j).Name()] = true
			}
		}
	}
	var out []string
	for name, by := range declared {
		if len(by) > 1 {
			slices.Sort(by)
			out = append(out, fmt.Sprintf("%s promoted by %s", name, strings.Join(by, " and ")))
		}
		if shallow[name] && !slices.Contains(allowed, name) {
			out = append(out, fmt.Sprintf("%s of %s hidden", name, by[0]))
		}
	}
	slices.Sort(out)
	return out
}

// gameType type-checks the files and gives their Game.
func gameType(t *testing.T, fset *token.FileSet, files []*ast.File) *types.Named {
	t.Helper()
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	p, err := conf.Check("sim", fset, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p.Scope().Lookup("Game").Type().(*types.Named)
}

func TestTheViewsPromoteEachNameOnce(t *testing.T) {
	fset := token.NewFileSet()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, n := range names {
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, n, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	game := gameType(t, fset, files)
	// Segments and Offers are the market view's getters, hidden by Game's
	// own reads of those names (spec D643).
	for _, x := range promoted(game, "packageViews", "Segments", "Offers") {
		t.Error(x)
	}
	// The allowed two are hidden indeed.
	want := []string{"Offers of market.View hidden", "Segments of market.View hidden"}
	if got := promoted(game, "packageViews"); !slices.Equal(got, want) {
		t.Errorf("hidden = %q, want %q", got, want)
	}
}

func TestAPlantedDuplicateOrHiddenNameIsFound(t *testing.T) {
	const src = `package sim
type a struct{}
func (a) Twice() {}
func (a) Hidden() {}
type b struct{}
func (b) Twice() {}
type deep struct{ a; b }
type packageViews struct{ deep }
type Game struct{ packageViews }
func (Game) Hidden() {}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "planted.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Hidden of sim.a hidden", "Twice promoted by sim.a and sim.b"}
	if got := promoted(gameType(t, fset, []*ast.File{f}), "packageViews"); !slices.Equal(got, want) {
		t.Fatalf("found %q, want %q", got, want)
	}
}

// viewRead calls the view method m with 0 for each index, giving what it
// returns or the panic of an index out of range.
func viewRead(m reflect.Value) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = fmt.Sprint("panic: ", r)
		}
	}()
	in := make([]reflect.Value, m.Type().NumIn())
	for i := range in {
		in[i] = reflect.Zero(m.Type().In(i))
	}
	for _, r := range m.Call(in) {
		// A view holds pointers into its own game: what it reads is compared
		// by its reads.
		if !strings.HasSuffix(r.Type().Name(), "View") || r.Type().Name() == "RestoreView" {
			out += fmt.Sprintf("%+v;", r.Interface())
		}
	}
	return out
}

// The views are bound once, at build: a game just restored reads its own
// state, the one saved.
func TestTheViewsOfARestoredGameReadItsState(t *testing.T) {
	games := map[string]*Game{"durability": durGame(t), "hardware": newHardwareGame(t, Options{})}
	step(t, games["hardware"], 3600)
	// CashChecked is what the last tick run found, not state.
	skip := []string{"CashChecked"}
	for name, g := range games {
		r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
		if err != nil {
			t.Fatal(err)
		}
		want, got := reflect.ValueOf(g.packageViews), reflect.ValueOf(r.packageViews)
		full := reflect.ValueOf(&g.packageViews).Elem().Type()
		read := 0
		for i := range full.NumMethod() {
			m := full.Method(i)
			indexes := m.Type.NumIn() - 1
			for k := range indexes {
				if m.Type.In(k+1).Kind() != reflect.Int {
					indexes = -1
					break
				}
			}
			if indexes < 0 || slices.Contains(skip, m.Name) {
				continue
			}
			read++
			if a, b := viewRead(want.Method(i)), viewRead(got.Method(i)); a != b {
				t.Errorf("%s: %s restored reads\n%s\nwant\n%s", name, m.Name, b, a)
			}
		}
		if read < 60 {
			t.Errorf("%s: only %d reads compared", name, read)
		}
	}
}
