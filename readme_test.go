// Package readme_test holds the README to the SDK. It lives beside the README, not in the costfluent
// package, so a copy of that package carries no test that needs the README.
package readme_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// readmeName is a backticked Go name in the README, a method or a type and its field: `Name` or
// `Type.Field`.
var readmeName = regexp.MustCompile("`([A-Z][A-Za-z0-9]*(?:\\.[A-Z][A-Za-z0-9]*)?)`")

// TestReadmeNamesOnlyWhatThePackageExports fails when the README's Available Methods name a method,
// type or field the costfluent package does not declare, so the README cannot promise a method the
// SDK lacks.
func TestReadmeNamesOnlyWhatThePackageExports(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	section := availableMethods(t, string(readme))

	exported := exportedNames(t)
	names := readmeName.FindAllStringSubmatch(section, -1)
	if len(names) < 100 {
		t.Fatalf("found %d names in the README's Available Methods, want at least 100: the scan no longer reads the list", len(names))
	}
	for _, match := range names {
		for part := range strings.SplitSeq(match[1], ".") {
			if !exported[part] {
				t.Errorf("README.md, Available Methods, names `%s`, which the costfluent package does not declare", match[1])
			}
		}
	}
}

func availableMethods(t *testing.T, readme string) string {
	t.Helper()
	const heading = "\n## Available Methods\n"
	_, section, found := strings.Cut(readme, heading)
	if !found {
		t.Fatal("README.md has no Available Methods section")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	return section
}

// exportedNames is every exported function, method, type, field, constant and variable the
// costfluent package's non-test files declare.
func exportedNames(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("costfluent", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	add := func(ident *ast.Ident) {
		if ident.IsExported() {
			names[ident.Name] = true
		}
	}
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FuncDecl:
				add(n.Name)
			case *ast.TypeSpec:
				add(n.Name)
			case *ast.ValueSpec:
				for _, name := range n.Names {
					add(name)
				}
			case *ast.Field:
				for _, name := range n.Names {
					add(name)
				}
			}
			return true
		})
	}
	return names
}
