//ff:func feature=tango type=codegen control=sequence
//ff:what resolveAliasImport — resolves one See alias into its importSpec: a TANGO package by the registry's path, a Go package by its See path
package gen

import "github.com/toulminhq/tangocore/go/pkg/ast"

// resolveAliasImport resolves a single See alias into an importSpec bound to
// the alias's Go import name (goImportName). An alias in tango names a TANGO
// package, whose generated code's import path the registry resolved
// (GenerateOptions.Imports). Any other alias is a Go package: its logical
// See path mapped by resolveSeePath under the document's module
// (docModulePath), or "tango/<alias>" when no See declares it.
func resolveAliasImport(doc *ast.Document, alias string, tango map[string]string) importSpec {
	if path, ok := tango[alias]; ok {
		return importSpec{Alias: goImportName(alias), Path: path}
	}
	path := "tango/" + alias
	if see, ok := findSee(doc, alias); ok {
		path = see.Package
	}
	return importSpec{Alias: goImportName(alias), Path: resolveSeePath(path, docModulePath(doc))}
}
