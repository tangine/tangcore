//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what buildAliasImports — resolves every used See alias into a sorted importSpec list
package gen

import (
	"sort"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// buildAliasImports resolves every See alias the document actually uses
// (collectUsedAliases — calls and checking targets alike) into an importSpec
// (resolveAliasImport), sorted by alias for deterministic output. The kind of
// an alias is not decided here: tango, the aliases naming TANGO packages
// with their resolved import paths, comes from the registry through
// GenerateOptions.Imports.
func buildAliasImports(doc *ast.Document, tango map[string]string) []importSpec {
	used := collectUsedAliases(doc)
	aliases := make([]string, 0, len(used))
	for a := range used {
		aliases = append(aliases, a)
	}
	sort.Strings(aliases)
	specs := make([]importSpec, 0, len(aliases))
	for _, a := range aliases {
		specs = append(specs, resolveAliasImport(doc, a, tango))
	}
	return specs
}
