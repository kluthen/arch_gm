package sim

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// Every entryKind constant has a row in entryKinds: a missing row would
// give the entry the zero class and sort it silently ahead of all others.
// The constants are read from queue.go itself, so a kind added without its
// row fails here.
func TestEveryEntryKindHasARow(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "queue.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		typed := false
		for _, spec := range gen.Specs {
			vs := spec.(*ast.ValueSpec)
			if id, ok := vs.Type.(*ast.Ident); ok {
				typed = id.Name == "entryKind"
			}
			if typed {
				for _, n := range vs.Names {
					kinds = append(kinds, n.Name)
				}
			}
		}
	}
	if len(kinds) == 0 {
		t.Fatal("no entryKind constant found in queue.go")
	}
	if len(entryKinds) != len(kinds)+1 {
		t.Errorf("entryKinds has %d slots for %d kinds (slot 0 is unused)", len(entryKinds), len(kinds))
	}
	for k := 1; k < len(entryKinds); k++ {
		if entryKinds[k].class == 0 {
			t.Errorf("entry kind %d has no row in entryKinds (class 0)", k)
		}
	}
}
