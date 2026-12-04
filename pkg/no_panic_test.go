package pkg

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

type posSpan struct {
	start, end token.Pos
}

func inSpans(spans []posSpan, pos token.Pos) bool {
	for _, s := range spans {
		if pos >= s.start && pos <= s.end {
			return true
		}
	}
	return false
}

// TestFactCoreHasNoPanicCalls enforces the kernel error contract: entry points
// and helpers return errors instead of panicking, so callers never observe a
// crash from input handling. Embedded-data integrity belongs to init-time
// validation, which makes func init() the only sanctioned panic site.
func TestFactCoreHasNoPanicCalls(t *testing.T) {
	fset := token.NewFileSet()
	walkErr := filepath.WalkDir(".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		var initSpans []posSpan
		ast.Inspect(file, func(n ast.Node) bool {
			if fd, ok := n.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == "init" && fd.Body != nil {
				initSpans = append(initSpans, posSpan{start: fd.Body.Pos(), end: fd.Body.End()})
			}
			return true
		})
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			ident, ok := call.Fun.(*ast.Ident)
			if !ok || ident.Name != "panic" || ident.Obj != nil {
				return true
			}
			if inSpans(initSpans, call.Pos()) {
				return true
			}
			t.Errorf("%s: panic outside func init() violates the kernel error contract",
				fset.Position(call.Pos()))
			return true
		})
		return nil
	})
	if walkErr != nil {
		t.Fatal(walkErr)
	}
}
