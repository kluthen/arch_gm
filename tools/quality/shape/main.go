// shape measures the Go code's shape for make quality (docs/quality.md),
// stdlib only:
//
//	go run ./tools/quality/shape [-types <exceptions file>] [-game <owners table>] <dir>...
//
// It prints a JSON report of the coding rules' size limits (CLAUDE.md,
// "Coding rules"): function lines, nesting and file lines. For each
// limit, the offenders and the total excess over it, so that splitting an
// offender always lowers the figure. Test files, generated files and
// testdata are out, as for the other Go figures. Functions are the
// declarations and the literals, each counted on its own, as ESLint counts
// the UI's.
//
// The per-type limits (methods per type, fields per struct) have no total:
// the report lists every type over a limit ("types") with its ceiling from
// the exceptions file, and with -types the tool exits 1 when one is not on
// the list, is over its ceiling, or is listed without being over its limit.
// The file's format is in the type exceptions' own header
// (tools/quality/type-exceptions.txt).
//
// It also measures what the size budget holds ("sizes", sizes.go): each
// package's functions and lines, and with -game the figures of sim.Game, the
// read-only views read from the ownership table. It fails on none of them:
// tools/quality/sizes.mjs compares them with tools/quality/package-sizes.txt.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The limits of CLAUDE.md's "Coding rules" section.
const (
	maxFunctionLines = 200
	maxNesting       = 5
	maxFileLines     = 600
	maxMethods       = 40
	maxFields        = 20
)

// Offender is one measured item over its limit.
type Offender struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Name   string `json:"name"`
	Value  int    `json:"value"`
	Excess int    `json:"excess"`
}

// Figure is one limit, its offenders and their total excess.
type Figure struct {
	Limit       int        `json:"limit"`
	TotalExcess int        `json:"total_excess"`
	Offenders   []Offender `json:"offenders"`
}

// Report is the tool's output.
type Report struct {
	FunctionLines *Figure       `json:"function_lines"`
	Nesting       *Figure       `json:"nesting"`
	FileLines     *Figure       `json:"file_lines"`
	Types         []TypeFinding `json:"types"`
	Sizes         *Sizes        `json:"sizes"`
}

func newFigure(limit int) *Figure { return &Figure{Limit: limit, Offenders: []Offender{}} }

func (f *Figure) add(file string, line int, name string, value int) {
	if value <= f.Limit {
		return
	}
	f.Offenders = append(f.Offenders, Offender{file, line, name, value, value - f.Limit})
	f.TotalExcess += value - f.Limit
}

func (f *Figure) sort() {
	sort.Slice(f.Offenders, func(i, j int) bool {
		a, b := f.Offenders[i], f.Offenders[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Name < b.Name
	})
}

var generated = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`)

// goFiles lists the code files under the directories, sorted.
func goFiles(dirs []string) ([]string, error) {
	var out []string
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if n := d.Name(); n == "testdata" || n == "node_modules" || strings.HasPrefix(n, ".") && p != dir {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
				out = append(out, filepath.ToSlash(p))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(out)
	return out, nil
}

// fromTestdata fails on each import of a package under a testdata folder,
// which no measure reads.
func fromTestdata(file string, af *ast.File) (errs []error) {
	for _, im := range af.Imports {
		if strings.Contains(im.Path.Value[1:len(im.Path.Value)-1]+"/", "/testdata/") {
			errs = append(errs, fmt.Errorf("%s imports %s: testdata/ is not measured, so only tests may", file, im.Path.Value))
		}
	}
	return errs
}

// Measure reads the code files under the directories.
func Measure(dirs []string) (*Report, error) {
	files, err := goFiles(dirs)
	if err != nil {
		return nil, err
	}
	r := &Report{
		FunctionLines: newFigure(maxFunctionLines),
		Nesting:       newFigure(maxNesting),
		FileLines:     newFigure(maxFileLines),
	}
	methods := map[string]*Offender{} // by package directory and type
	fields := map[string]*Offender{}
	packages := tallies{}
	var unmeasured []error
	r.Sizes = &Sizes{Roots: dirs, Files: files}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		if generated.Match(src[:min(len(src), 2000)]) {
			continue
		}
		fset := token.NewFileSet()
		af, err := parser.ParseFile(fset, f, src, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		unmeasured = append(unmeasured, fromTestdata(f, af)...)
		lines := strings.Count(string(src), "\n") + boolInt(!strings.HasSuffix(string(src), "\n") && len(src) > 0)
		r.FileLines.add(f, 1, f, lines)
		packages.add(f, lines, af)
		measureFile(r, fset, f, af, methods, fields)
	}
	if err := errors.Join(unmeasured...); err != nil {
		return nil, err
	}
	r.Sizes.Packages = packages.sizes()
	r.Types = typeFindings(methods, fields)
	for _, fg := range []*Figure{r.FunctionLines, r.Nesting, r.FileLines} {
		fg.sort()
	}
	return r, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func measureFile(r *Report, fset *token.FileSet, file string, af *ast.File, methods, fields map[string]*Offender) {
	line := func(p token.Pos) int { return fset.Position(p).Line }
	name := func(fn *ast.FuncDecl) string {
		if fn.Recv != nil && len(fn.Recv.List) > 0 {
			return recvType(fn.Recv.List[0].Type) + "." + fn.Name.Name
		}
		return fn.Name.Name
	}
	ast.Inspect(af, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if n.Body != nil {
				r.FunctionLines.add(file, line(n.Pos()), name(n), line(n.End())-line(n.Pos())+1)
				r.Nesting.add(file, line(n.Pos()), name(n), depth(n.Body))
			}
			if n.Recv != nil && len(n.Recv.List) > 0 {
				key := filepath.Dir(file) + " " + recvType(n.Recv.List[0].Type)
				m := methods[key]
				if m == nil {
					m = &Offender{File: file, Line: line(n.Pos()), Name: recvType(n.Recv.List[0].Type)}
					methods[key] = m
				}
				m.Value++
			}
		case *ast.FuncLit:
			r.FunctionLines.add(file, line(n.Pos()), "func literal", line(n.End())-line(n.Pos())+1)
			r.Nesting.add(file, line(n.Pos()), "func literal", depth(n.Body))
		case *ast.TypeSpec:
			if st, ok := n.Type.(*ast.StructType); ok {
				fields[filepath.Dir(file)+" "+n.Name.Name] = &Offender{File: file, Line: line(n.Pos()), Name: n.Name.Name, Value: fieldCount(st)}
			}
		}
		return true
	})
}

func recvType(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.StarExpr:
		return recvType(e.X)
	case *ast.IndexExpr:
		return recvType(e.X)
	case *ast.IndexListExpr:
		return recvType(e.X)
	case *ast.Ident:
		return e.Name
	}
	return "?"
}

func fieldCount(st *ast.StructType) int {
	n := 0
	for _, f := range st.Fields.List {
		n += max(1, len(f.Names))
	}
	return n
}

// depth is the deepest nesting of control statements (if, for, range,
// switch, type switch, select) in a body, as ESLint's max-depth counts it:
// an else-if stays on its if's level, and a function literal's body is
// measured on its own.
func depth(body ast.Node) int { return nested(body, 0) }

// nested is the deepest level reached below n, which sits at level d.
func nested(n ast.Node, d int) int {
	deepest := d
	ast.Inspect(n, func(c ast.Node) bool {
		if c == n || c == nil {
			return c != nil
		}
		switch c.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			deepest = max(deepest, control(c, d))
			return false
		}
		return true
	})
	return deepest
}

// control is the deepest level reached in a control statement found at level d.
func control(c ast.Node, d int) int {
	if ifs, ok := c.(*ast.IfStmt); ok && ifs.Else != nil {
		deepest := d + 1
		for _, p := range []ast.Node{ifs.Init, ifs.Cond, ifs.Body} {
			if p != nil {
				deepest = max(deepest, nested(p, d+1))
			}
		}
		if e, ok := ifs.Else.(*ast.IfStmt); ok {
			return max(deepest, control(e, d))
		}
		return max(deepest, nested(ifs.Else, d+1))
	}
	return nested(c, d+1)
}

func main() {
	var exceptions, table string
	flag.StringVar(&exceptions, "types", "", "the per-type exceptions file")
	flag.StringVar(&table, "game", "", "the ownership table: measure sim.Game too")
	flag.Parse()
	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: shape [-types <exceptions file>] [-game <owners table>] <dir>...")
		os.Exit(2)
	}
	r, err := Measure(args)
	if err == nil && table != "" {
		err = measureSimGame(r, table)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "shape:", err)
		os.Exit(1)
	}
	pass := true
	if exceptions != "" {
		if pass, err = checkTypes(r, exceptions); err != nil {
			fmt.Fprintln(os.Stderr, "shape:", err)
			os.Exit(1)
		}
	}
	out, _ := json.MarshalIndent(r, "", "  ")
	fmt.Println(string(out))
	if !pass {
		os.Exit(1)
	}
}
