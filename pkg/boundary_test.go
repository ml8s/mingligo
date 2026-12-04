package pkg

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestFactCoreDoesNotImportAdapters keeps MingliGo independently consumable as
// a Go library. MCP transport and product-facing adapters stay under examples.

func TestFactCoreDoesNotImportAdapters(t *testing.T) {
	forbidden := map[string]string{
		"github.com/ml8s/mingligo/examples": "API example",
		"github.com/ml8s/mingligo/internal": "service internal",
	}

	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imported := range file.Imports {
			importPath := strings.Trim(imported.Path.Value, `"`)
			for prefix, kind := range forbidden {
				if strings.HasPrefix(importPath, prefix) {
					t.Fatalf("%s imports %s dependency %q", path, kind, importPath)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
