//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what ImportNames — the file-scope names gen's import block binds for doc, without touching the filesystem
package gen

import (
	"sort"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// ImportNames returns the identifiers the generated file's import block
// binds for doc — the same set docImports emits (tangine always; tangdown,
// time gated by collectFlags; every used See
// alias (calls and checking targets), imported under its Go import name, goImportName) — sorted. Unlike
// docImports it never resolves import paths, so it does no filesystem IO
// and cannot fail. Exported for validate's identifier-collision checks.
func ImportNames(doc *ast.Document) []string {
	f := collectFlags(doc)
	gates := map[string]bool{
		"tangine":  true,
		"tangdown":    f.NeedsTangdown,
		"tangdownFmt": f.DynamicOptions,
		"time":     f.NeedsTime,
	}
	for a := range collectUsedAliases(doc) {
		gates[goImportName(a)] = true
	}
	var names []string
	for n, on := range gates {
		if on {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}
