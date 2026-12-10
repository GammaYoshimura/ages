package core_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCorePurity(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "testdata" {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			checkSourcePurity(t, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func checkSourcePurity(t *testing.T, path string) {
	t.Helper()
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, path, nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	var clockPackage string
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		for _, forbidden := range []string{"net", "database/sql", "os"} {
			if importPath == forbidden || strings.HasPrefix(importPath, forbidden+"/") {
				t.Errorf("%s: core no puede importar %q", positions.Position(spec.Pos()), importPath)
			}
		}
		if importPath == "time" {
			clockPackage = "time"
			if spec.Name != nil {
				clockPackage = spec.Name.Name
			}
		}
	}
	if clockPackage == "" {
		return
	}

	ast.PreorderStack(file, nil, func(node ast.Node, ancestors []ast.Node) bool {
		identifier, ok := node.(*ast.Ident)
		if !ok || identifier.Name != "Now" {
			return true
		}
		selector, ok := ancestors[len(ancestors)-1].(*ast.SelectorExpr)
		if ok && selector.Sel == identifier {
			qualifier, ok := selector.X.(*ast.Ident)
			if ok && qualifier.Name == clockPackage && qualifier.Obj == nil {
				t.Errorf("%s: core no puede usar time.Now", positions.Position(node.Pos()))
			}
		} else if clockPackage == "." && identifier.Obj == nil {
			t.Errorf("%s: core no puede usar time.Now", positions.Position(node.Pos()))
		}
		return true
	})
}
