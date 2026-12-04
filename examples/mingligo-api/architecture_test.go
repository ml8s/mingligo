// Architecture tests for the mingligo-api main package.
package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract"
)

func TestDomainCoreHasNoTransportDependencies(t *testing.T) {
	forbidden := map[string]string{
		"github.com/ml8s/mingligo/examples/":     "API example",
		"github.com/ml8s/mingligo/internal/":     "service internal",
		"github.com/modelcontextprotocol/go-sdk": "MCP SDK",
		"net/http":                               "HTTP",
	}

	root := filepath.Join("..", "..", "pkg")
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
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

func TestContractOwnershipStaysInAPI(t *testing.T) {
	root := filepath.Join("..", "..", "pkg")
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && entry.Name() == "contract" && path != root {
			t.Fatalf("domain contract package is forbidden: %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRoutesAndPublishedMethodsMatch(t *testing.T) {
	published := apicontract.MethodNames()
	routed := make([]string, 0, len(routes()))
	for _, rt := range routes() {
		routed = append(routed, rt.method)
	}
	if len(routed) != len(published) {
		t.Fatalf("route count = %d, published method count = %d", len(routed), len(published))
	}
	if !slices.Equal(routed, published) {
		t.Fatalf("routes and published methods differ:\nrouted=%v\npublished=%v", routed, published)
	}
}

func TestNoMCPSDKImports(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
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
			if strings.HasPrefix(importPath, "github.com/modelcontextprotocol/go-sdk") {
				t.Fatalf("%s imports the MCP SDK: %q", path, importPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
