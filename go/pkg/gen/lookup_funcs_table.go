//ff:func feature=tango type=analyzer control=sequence
//ff:what lookupFuncsTable — returns the alias's Funcs table, loading it once per CheckFuncs call
package gen

import "github.com/toulminhq/tangocore/go/pkg/ast"

// lookupFuncsTable returns the Funcs table of the package alias resolves to,
// reading it on first use and caching the result.
func lookupFuncsTable(doc *ast.Document, alias string, cache map[string]*funcsTable) *funcsTable {
	if t, ok := cache[alias]; ok {
		return t
	}
	t := loadFuncsTable(doc, alias)
	cache[alias] = t
	return t
}
