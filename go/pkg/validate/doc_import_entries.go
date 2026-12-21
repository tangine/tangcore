//ff:func feature=tangdown type=validator control=sequence
//ff:what docImportEntries — the import names a document's generated file binds (fixed imports and See aliases)
package validate

import "github.com/tangine/tangcore/go/pkg/ast"

// docImportEntries lists the import names the generated file of doc may bind
// — the fixed imports (fixedImportNames, a superset that also covers what the
// package's shared helper file imports for doc) owned by `import "<name>"`,
// then every See alias's import name (seeImportEntries) at its declaration
// line. An import binds its name in its own file, and Go forbids the same name
// in the package block, so these must not equal a package-level identifier
// another document of the package declares.
func docImportEntries(doc *ast.Document) []goIdentEntry {
	return append(reservedEntries("import", fixedImportNames(doc)), seeImportEntries(doc)...)
}
