//ff:func feature=tangdown type=analyzer control=sequence
//ff:what loadFuncsTable — resolves an alias to its Go package and reads its Funcs registry from source
package gen

import (
	"path/filepath"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// loadFuncsTable resolves a "using" alias to its Go import path the same way
// gen imports a Go-package alias (resolveAliasImport), locates the package from the
// document's directory and reads its Funcs variable. A package without Funcs
// yields a table with Declared false. When the package cannot be located or
// parsed, or Funcs exists but is not a readable map literal, the table's
// Problem says so (on one line) and it has no entries: its call sites are
// not checked, and CheckFuncs reports the problem once at the See (TGV-040).
func loadFuncsTable(doc *ast.Document, alias string) *funcsTable {
	spec := resolveAliasImport(doc, alias, nil)
	files, err := parsePackageFiles(goSourceDir(filepath.Dir(doc.Path)), spec.Path)
	if err != nil {
		return &funcsTable{ImportPath: spec.Path, Problem: strings.Join(strings.Fields(err.Error()), " ")}
	}
	exports := generatedExports(files)
	value, declared := findFuncsVar(files)
	if !declared {
		return &funcsTable{ImportPath: spec.Path, Exports: exports}
	}
	entries, ok := readFuncsEntries(value, files)
	if !ok {
		return &funcsTable{ImportPath: spec.Path, Declared: true, Problem: "Funcs of Go package \"" + spec.Path + "\" cannot be read statically: it must be a map literal (tangine.Registry{…}) whose keys are string literals"}
	}
	return &funcsTable{ImportPath: spec.Path, Declared: true, Entries: entries, Exports: exports}
}
