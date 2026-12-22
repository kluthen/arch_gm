package sim

import (
	"encoding/json"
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

	"github.com/kluthen/arch_gm/internal/registry"
)

// declaring adds to declared the types declaring each exported name, t's and
// those embedded in it.
func declaring(t types.Type, declared map[string][]string) {
	if n, _ := types.Unalias(t).(*types.Named); n != nil {
		for i := range n.NumMethods() {
			if m := n.Method(i); m.Exported() {
				declared[m.Name()] = append(declared[m.Name()], types.TypeString(n, func(p *types.Package) string { return p.Name() }))
			}
		}
	}
	if s, ok := t.Underlying().(*types.Struct); ok {
		for i := range s.NumFields() {
			if f := s.Field(i); f.Embedded() {
				declaring(f.Type(), declared)
			}
		}
	}
}

// promoted are what the embedding of the reads may not do, in the package's
// Game. The struct named reads holds the join types and, under it, the views:
// two views, or two join types, declaring one exported name (the compiler
// reports it only where the name is used, and a method set drops it in
// silence); and a view's name hidden by a join type's, or a name of either by
// a declaration of Game, of another of Game's embedded structs, or by one of
// its fields, other than the names allowed.
func promoted(game *types.Named, reads string, allowed ...string) []string {
	views := map[string][]string{} // the view types declaring each name
	joins := map[string][]string{} // the join types declaring each name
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
		if f.Name() == reads {
			s := f.Type().Underlying().(*types.Struct)
			for j := range s.NumFields() {
				switch e := s.Field(j); {
				case !e.Embedded():
				case e.Name() == "packageViews":
					declaring(e.Type(), views)
				default:
					declaring(e.Type(), joins)
				}
			}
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
	for k, declared := range []map[string][]string{views, joins} {
		for name, by := range declared {
			if len(by) > 1 {
				slices.Sort(by)
				out = append(out, fmt.Sprintf("%s promoted by %s", name, strings.Join(by, " and ")))
			}
			underJoin := k == 0 && len(joins[name]) > 0
			if (shallow[name] || underJoin) && !slices.Contains(allowed, name) {
				out = append(out, fmt.Sprintf("%s of %s hidden", name, by[0]))
			}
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

// @test-link [[specification_sim_package_views]]
// @test-link [[specification_sim_join_reads]]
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
	// Segments and Offers are the market view's getters, hidden by the
	// player-facing joins of those names (spec D643, D646).
	for _, x := range promoted(game, "gameReads", "Segments", "Offers") {
		t.Error(x)
	}
	// The allowed two are hidden indeed.
	want := []string{"Offers of market.View hidden", "Segments of market.View hidden"}
	if got := promoted(game, "gameReads"); !slices.Equal(got, want) {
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
func (a) Under() {}
type deep struct{ a; b }
type packageViews struct{ deep }
type j struct{}
func (j) Under() {}
func (j) Both() {}
type k struct{}
func (k) Both() {}
type gameReads struct{ j; k; packageViews }
type Game struct{ gameReads }
func (Game) Hidden() {}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "planted.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Both promoted by sim.j and sim.k", "Hidden of sim.a hidden", "Twice promoted by sim.a and sim.b", "Under of sim.a hidden"}
	if got := promoted(gameType(t, fset, []*ast.File{f}), "gameReads"); !slices.Equal(got, want) {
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

// The views and the joins are bound once, at build: a game just restored reads
// its own state, the one saved.
//
// @test-link [[specification_sim_package_views]]
// @test-link [[specification_sim_join_reads]]
func TestTheViewsOfARestoredGameReadItsState(t *testing.T) {
	games := map[string]*Game{"durability": durGame(t), "hardware": newHardwareGame(t, Options{})}
	step(t, games["hardware"], 3600)
	// CashChecked is what the last tick run found, not state, and the
	// validator's records are never encoded.
	skip := []string{"CashChecked", "DrawnFailures", "RenewalDraws", "PushWon"}
	for name, g := range games {
		r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
		if err != nil {
			t.Fatal(err)
		}
		want, got := reflect.ValueOf(g.gameReads), reflect.ValueOf(r.gameReads)
		full := reflect.ValueOf(&g.gameReads).Elem().Type()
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

// scribble overwrites every map and slice b reaches, its own last.
func scribble(b registry.Block) {
	for name, v := range b {
		for i := range v.Items {
			v.Items[i] = registry.Value{}
		}
		for _, x := range v.Blocks {
			scribble(x)
		}
		scribble(v.Record)
		if v.Objective != nil {
			scribble(v.Objective.Params)
			v.Objective.Kind = ""
		}
		for _, e := range v.Effects {
			scribble(e.Params)
		}
		clear(v.Effects)
		b[name] = registry.Value{}
	}
	if b != nil {
		b["scribbled"] = registry.Value{}
	}
}

// staysAfter fails when scribbling over what read gave changes what it gives
// next, compared as JSON.
func staysAfter[T any](t *testing.T, read func() T, scribble func(T)) {
	t.Helper()
	text := func(x T) string {
		b, err := json.Marshal(x)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	got := read()
	want := text(got)
	scribble(got)
	if now := text(read()); now != want {
		t.Errorf("writing through the result changed the game:\n%s\nwant\n%s", now, want)
	}
}

// acceptedEffectsGame is a game whose offer, with every effect, is accepted.
func acceptedEffectsGame(t *testing.T) *Game {
	t.Helper()
	g := newGame(t, effectsSpec(allEffects), Options{})
	stepTo(t, g, offerTick+1)
	g.Queue(answer("accept_offer", "deal"))
	stepTo(t, g, offerTick+2)
	return g
}

// @test-link [[specification_sim_join_reads]]
func TestTheObjectiveTermsHandOutNoneOfTheGame(t *testing.T) {
	g := acceptedEffectsGame(t)
	staysAfter(t, g.ObjectiveTerms, func(terms []ObjectiveTerms) {
		for _, o := range terms {
			scribble(o.Params)
		}
	})
}

// @test-link [[specification_sim_join_reads]]
func TestTheOffersHandOutNoneOfTheGame(t *testing.T) {
	g := acceptedEffectsGame(t)
	staysAfter(t, g.Offers, func(offers []OfferInfo) {
		for _, e := range offers[0].Effects {
			scribble(e.Params)
		}
	})
}

// @test-link [[specification_sim_package_views]]
func TestTheOfferTermsHandOutNoneOfTheGame(t *testing.T) {
	g := acceptedEffectsGame(t)
	read := func() registry.Offer { return g.marketView.Offers().Terms(0) }
	staysAfter(t, read, func(o registry.Offer) {
		for _, e := range o.Effects {
			scribble(e.Params)
		}
		clear(o.Effects)
	})
}
