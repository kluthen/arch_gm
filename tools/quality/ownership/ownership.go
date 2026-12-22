// Package ownership checks that no function touches an unexported field of a
// type whose state belongs to another owner (specs/versions/v0.5.2/master-spec.md
// §13.2). It reads the engine's packages with go/types and a table of owners
// (owners.txt): the state types each owns, the files of free functions each
// owns, a "split" mark and a "done" mark.
//
// An owner marked split or done is held to the rule from the chunk that
// separates it: a function owned by anyone else that reads or writes an
// unexported field of one of its types is a violation, and so is a function of
// the owner that does the same to a type another owner has. An owner not yet
// split is held to nothing. A function's owner is its receiver type's owner,
// or the owner of its file's free functions; a function with neither is the
// coordinator's and has no owner.
//
// The split guard (spec D622): in the files of an owner marked split or done,
// no declaration names or reaches a value of the coordinator's types (a
// method on them, a parameter, a field, a variable, any expression of one):
// an owner's logic is on its own types, handed concrete pointers, never the
// coordinator.
//
// A view type's methods are held to the view rule (views.go): every type named
// View or ending in View, and the types a "view" record names.
//
// The table's format, one record per line, "#" starts a comment:
//
//	owner NAME
//	type  NAME PKGDIR TYPE...   the state types NAME owns (PKGDIR is relative to the repository root)
//	files NAME FILE...          the files whose free functions NAME owns
//	split NAME                  NAME is held to the rule
//	done  NAME                  NAME's package passes; held, and never goes back
//	coordinator PKGDIR TYPE...  the coordinator's types, which no held owner's file reaches
//	view  PKGDIR TYPE...        types held to the view rule beside those named for it
//	exempt PKGDIR...            packages with no state of the game, so no owner (coverage.go)
package ownership

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Owner is one row of the table.
type Owner struct {
	Name  string
	Types []string // "pkgdir TypeName"
	Files []string // file paths relative to the root
	Split bool
	Done  bool
}

// Held tells that the rule binds the owner.
func (o *Owner) Held() bool { return o.Split || o.Done }

// Table is the parsed owners.txt.
type Table struct {
	Owners    map[string]*Owner
	typeOwner map[string]string // "pkgdir TypeName" to owner
	fileOwner map[string]string
	// Coordinator are the coordinator's types, "pkgdir TypeName".
	Coordinator []string
	// Views are the types the view rule holds by name, "pkgdir TypeName".
	Views []string
	// Exempt are the packages that need no owner.
	Exempt []string
}

// coordinatorHolder is a violation's Holder when it reaches the
// coordinator's types.
const coordinatorHolder = "coordinator"

// ParseTable reads a table, failing on an unknown record, an unknown owner,
// or a type or file two owners claim.
func ParseTable(r io.Reader) (*Table, error) {
	t := &Table{Owners: map[string]*Owner{}, typeOwner: map[string]string{}, fileOwner: map[string]string{}}
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line, _, _ := strings.Cut(sc.Text(), "#")
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if err := t.record(f); err != nil {
			return nil, fmt.Errorf("owners table line %d: %w", n, err)
		}
	}
	return t, sc.Err()
}

func (t *Table) record(f []string) error {
	if len(f) < 2 {
		return fmt.Errorf("%q needs an owner", f[0])
	}
	switch f[0] {
	case "coordinator":
		return t.recordCoordinator(f)
	case "view":
		return t.recordViews(f)
	case "exempt":
		t.Exempt = append(t.Exempt, f[1:]...)
		return nil
	case "owner":
		return t.recordOwner(f[1])
	}
	o := t.Owners[f[1]]
	if o == nil {
		return fmt.Errorf("owner %s is not declared", f[1])
	}
	args := f[2:]
	switch f[0] {
	case "split":
		o.Split = true
	case "done":
		o.Done = true
	case "type":
		return t.recordTypes(o, args)
	case "files":
		return t.recordFiles(o, args)
	default:
		return fmt.Errorf("unknown record %q", f[0])
	}
	return nil
}

func (t *Table) recordCoordinator(f []string) error {
	if len(f) < 3 {
		return fmt.Errorf("coordinator needs a package directory and a type")
	}
	for _, name := range f[2:] {
		t.Coordinator = append(t.Coordinator, f[1]+" "+name)
	}
	return nil
}

func (t *Table) recordViews(f []string) error {
	if len(f) < 3 {
		return fmt.Errorf("view needs a package directory and a type")
	}
	for _, name := range f[2:] {
		t.Views = append(t.Views, f[1]+" "+name)
	}
	return nil
}

func (t *Table) recordOwner(name string) error {
	if t.Owners[name] != nil {
		return fmt.Errorf("owner %s declared twice", name)
	}
	t.Owners[name] = &Owner{Name: name}
	return nil
}

func (t *Table) recordTypes(o *Owner, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("type needs a package directory and a type")
	}
	for _, name := range args[1:] {
		k := args[0] + " " + name
		if prev, dup := t.typeOwner[k]; dup {
			return fmt.Errorf("type %s is owned by %s and %s", k, prev, o.Name)
		}
		t.typeOwner[k] = o.Name
		o.Types = append(o.Types, k)
	}
	return nil
}

func (t *Table) recordFiles(o *Owner, args []string) error {
	for _, file := range args {
		if prev, dup := t.fileOwner[file]; dup {
			return fmt.Errorf("file %s is owned by %s and %s", file, prev, o.Name)
		}
		t.fileOwner[file] = o.Name
		o.Files = append(o.Files, file)
	}
	return nil
}

// LoadTable reads the table at a path.
func LoadTable(path string) (*Table, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseTable(strings.NewReader(string(src)))
}

// Violation is one function touching another owner's private field, or one
// declaration of a held owner's file reaching the coordinator's types (Holder
// "coordinator", Field the type).
type Violation struct {
	Pos      string // file:line
	Function string
	Field    string // pkgdir Type.field, or pkgdir Type for the coordinator's
	Owner    string // the function's owner, "" for the coordinator's
	Holder   string // the field's type's owner
	Write    bool
}

func (v Violation) String() string {
	if v.Holder == viewHolder {
		return fmt.Sprintf("%s: view method %s %s", v.Pos, v.Function, v.Field)
	}
	who := v.Owner
	if who == "" {
		who = "no owner"
	}
	verb := "reads"
	switch {
	case v.Holder == coordinatorHolder:
		verb = "reaches"
	case v.Write:
		verb = "writes"
	}
	return fmt.Sprintf("%s: %s (%s) %s %s of %s", v.Pos, v.Function, who, verb, v.Field, v.Holder)
}

// PackageDirs lists, relative to root, a directory and every directory under
// it that holds code files, testdata excluded.
func PackageDirs(root, dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if codeFile(p) {
			rel, _ := filepath.Rel(root, filepath.Dir(p))
			rel = filepath.ToSlash(rel)
			if len(out) == 0 || out[len(out)-1] != rel {
				out = append(out, rel)
			}
		}
		return nil
	})
	return out, err
}

func codeFile(p string) bool {
	return strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go")
}

// Check type-checks the packages (directories relative to root) and returns
// the violations of the table, sorted. A type or file the table names that the
// packages do not hold is an error: a rename must reach the table.
func Check(root string, t *Table, dirs []string) ([]Violation, error) {
	c := &checker{root: root, t: t, fset: token.NewFileSet(), declared: map[string]bool{}}
	c.imp = importer.ForCompiler(c.fset, "source", nil)
	for _, d := range dirs {
		if err := c.pkg(d); err != nil {
			return nil, err
		}
	}
	if err := c.tableHolds(dirs); err != nil {
		return nil, err
	}
	sort.Slice(c.out, func(i, j int) bool { return c.out[i].String() < c.out[j].String() })
	return c.out, nil
}

type checker struct {
	root     string
	t        *Table
	fset     *token.FileSet
	imp      types.Importer
	declared map[string]bool // "pkgdir Type" and "file" found
	out      []Violation
	seen     map[string]bool
}

func (c *checker) pkg(dir string) error {
	names, err := filepath.Glob(filepath.Join(c.root, dir, "*.go"))
	if err != nil {
		return err
	}
	var files []*ast.File
	for _, n := range names {
		if !codeFile(n) {
			continue
		}
		f, err := parser.ParseFile(c.fset, n, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		files = append(files, f)
		rel, _ := filepath.Rel(c.root, n)
		c.declared[filepath.ToSlash(rel)] = true
	}
	if len(files) == 0 {
		return nil
	}
	info := &types.Info{Selections: map[*ast.SelectorExpr]*types.Selection{}, Types: map[ast.Expr]types.TypeAndValue{},
		Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: c.imp}
	p, err := conf.Check(dir, c.fset, files, info)
	if err != nil {
		return fmt.Errorf("type-checking %s: %w", dir, err)
	}
	for _, name := range p.Scope().Names() {
		if _, ok := p.Scope().Lookup(name).(*types.TypeName); ok {
			c.declared[dir+" "+name] = true
		}
	}
	for _, f := range files {
		c.file(dir, f, info)
	}
	c.views(dir, files, info, p)
	return nil
}

func (c *checker) tableHolds(dirs []string) error {
	var missing []string
	for _, k := range c.t.Coordinator {
		if !c.declared[k] {
			missing = append(missing, fmt.Sprintf("coordinator: type %s", k))
		}
	}
	for _, k := range c.t.Views {
		if !c.declared[k] {
			missing = append(missing, fmt.Sprintf("view: type %s", k))
		}
	}
	for _, o := range c.t.Owners {
		for _, k := range o.Types {
			if !c.declared[k] {
				missing = append(missing, fmt.Sprintf("%s: type %s", o.Name, k))
			}
		}
		for _, f := range o.Files {
			if !c.declared[f] {
				missing = append(missing, fmt.Sprintf("%s: file %s", o.Name, f))
			}
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("the table names what packages %v do not hold:\n  %s", dirs, strings.Join(missing, "\n  "))
	}
	return nil
}

// file checks each top-level declaration under its owner.
func (c *checker) file(dir string, f *ast.File, info *types.Info) {
	rel, _ := filepath.Rel(c.root, c.fset.Position(f.Pos()).Filename)
	rel = filepath.ToSlash(rel)
	for _, d := range f.Decls {
		owner, name := c.t.fileOwner[rel], "package level"
		if fn, ok := d.(*ast.FuncDecl); ok {
			name = fn.Name.Name
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				if tn := recvName(fn.Recv.List[0].Type); tn != "" {
					name = tn + "." + name
					if o, ok := c.t.typeOwner[dir+" "+tn]; ok {
						owner = o
					}
				}
			}
		}
		c.decl(d, owner, name, info)
		if o := c.t.Owners[c.t.fileOwner[rel]]; o != nil && o.Held() {
			c.guard(d, o.Name, name, info)
		}
	}
}

// guard refuses a declaration of a held owner's file that names or reaches a
// value of the coordinator's types: every expression and every name it
// declares whose type is one of them, or a pointer to one, once per type.
func (c *checker) guard(d ast.Decl, owner, name string, info *types.Info) {
	seen := map[string]bool{}
	ast.Inspect(d, func(n ast.Node) bool {
		var t types.Type
		switch n := n.(type) {
		case *ast.Ident:
			if obj := info.Defs[n]; obj != nil {
				t = obj.Type()
			} else {
				t = info.TypeOf(n)
			}
		case ast.Expr:
			t = info.TypeOf(n)
		}
		if k := c.coordinatorType(t); k != "" && !seen[k] {
			seen[k] = true
			p := c.fset.Position(d.Pos())
			rel, _ := filepath.Rel(c.root, p.Filename)
			v := Violation{Pos: fmt.Sprintf("%s:%d", filepath.ToSlash(rel), p.Line), Function: name,
				Field: k, Owner: owner, Holder: coordinatorHolder}
			c.add(v, v.Pos+" "+v.Function+" "+v.Field)
		}
		return true
	})
}

// add keeps violation v once by its key: a package directory may be walked
// more than once.
func (c *checker) add(v Violation, key string) {
	if c.seen == nil {
		c.seen = map[string]bool{}
	}
	if !c.seen[key] {
		c.seen[key] = true
		c.out = append(c.out, v)
	}
}

// coordinatorType is "pkgdir TypeName" when t is one of the coordinator's
// types or a pointer to one, "" otherwise.
func (c *checker) coordinatorType(t types.Type) string {
	if t == nil {
		return ""
	}
	named, _ := deref(t).(*types.Named)
	if named == nil || named.Obj().Pkg() == nil {
		return ""
	}
	k := pkgDir(c.root, c.fset, named.Obj()) + " " + named.Obj().Name()
	for _, ct := range c.t.Coordinator {
		if ct == k {
			return k
		}
	}
	return ""
}

func (c *checker) decl(d ast.Decl, owner, name string, info *types.Info) {
	written := map[*ast.SelectorExpr]bool{}
	ast.Inspect(d, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, l := range n.Lhs {
				if s, ok := ast.Unparen(l).(*ast.SelectorExpr); ok {
					written[s] = true
				}
			}
		case *ast.IncDecStmt:
			if s, ok := ast.Unparen(n.X).(*ast.SelectorExpr); ok {
				written[s] = true
			}
		case *ast.SelectorExpr:
			if s := info.Selections[n]; s != nil && s.Kind() == types.FieldVal {
				c.touch(n.Sel.Pos(), owner, name, holder(s), s.Obj().Name(), written[n])
			}
		case *ast.CompositeLit:
			c.literal(n, owner, name, info)
		}
		return true
	})
}

// literal sees the fields a keyed struct literal sets as writes.
func (c *checker) literal(n *ast.CompositeLit, owner, name string, info *types.Info) {
	tv, ok := info.Types[n]
	if !ok {
		return
	}
	named, _ := deref(tv.Type).(*types.Named)
	if named == nil {
		return
	}
	if _, ok := named.Underlying().(*types.Struct); !ok {
		return
	}
	for _, e := range n.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok {
				c.touch(id.Pos(), owner, name, named, id.Name, true)
			}
		}
	}
}

func (c *checker) touch(pos token.Pos, owner, fn string, h *types.Named, field string, write bool) {
	if h == nil || token.IsExported(field) || h.Obj().Pkg() == nil {
		return
	}
	dir := pkgDir(c.root, c.fset, h.Obj())
	holder, ok := c.t.typeOwner[dir+" "+h.Obj().Name()]
	if !ok || holder == owner {
		return
	}
	if !c.t.Owners[holder].Held() && (owner == "" || !c.t.Owners[owner].Held()) {
		return
	}
	p := c.fset.Position(pos)
	rel, _ := filepath.Rel(c.root, p.Filename)
	v := Violation{Pos: fmt.Sprintf("%s:%d", filepath.ToSlash(rel), p.Line), Function: fn, Field: dir + " " + h.Obj().Name() + "." + field, Owner: owner, Holder: holder, Write: write}
	if c.seen == nil {
		c.seen = map[string]bool{}
	}
	if k := v.Function + " " + v.Field + " " + fmt.Sprint(write); !c.seen[k] {
		c.seen[k] = true
		c.out = append(c.out, v)
	}
}

// pkgDir is the directory, relative to root, of the package declaring obj.
func pkgDir(root string, fset *token.FileSet, obj types.Object) string {
	rel, err := filepath.Rel(root, filepath.Dir(fset.Position(obj.Pos()).Filename))
	if err != nil {
		return obj.Pkg().Path()
	}
	return filepath.ToSlash(rel)
}

// holder is the named type whose struct declares the selected field, found
// by following the path through embedded fields.
func holder(s *types.Selection) *types.Named {
	t := s.Recv()
	idx := s.Index()
	for _, i := range idx[:len(idx)-1] {
		st, ok := deref(t).Underlying().(*types.Struct)
		if !ok {
			return nil
		}
		t = st.Field(i).Type()
	}
	n, _ := deref(t).(*types.Named)
	return n
}

func deref(t types.Type) types.Type {
	if p, ok := t.(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

func recvName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.StarExpr:
		return recvName(e.X)
	case *ast.IndexExpr:
		return recvName(e.X)
	case *ast.IndexListExpr:
		return recvName(e.X)
	case *ast.Ident:
		return e.Name
	}
	return ""
}
