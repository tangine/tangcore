//ff:func feature=tangdown type=codegen control=sequence
//ff:what docImports — the imports a document's own declarations use (no shared helper)
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// docImports returns the imports the document's own declarations use: the
// tangine runtime for executable documents, the tangdown runtime (is-required checks, once
// guards), time (every tickers), and every See alias the document uses (TANGDOWN-package
// aliases by gc.Imports). The shared helpers' imports are helperImports.
func docImports(gc *genContext) []importSpec {
	d := gc.Doc
	if len(d.AbstractCases) > 0 && len(d.Cases)+len(d.Provides)+len(d.Internals) == 0 {
		// Only definitions emit code in a contract-only document.
		return buildAliasImports(&ast.Document{Defs: d.Defs, Sees: d.Sees}, gc.Imports)
	}
	specs := []importSpec{{Alias: "tangine", Path: "github.com/tangine/tangine/go/pkg/tangine"}}
	if gc.Flags.NeedsTangdown {
		specs = append(specs, importSpec{Alias: "tangdown", Path: "github.com/tangine/tangcore/go/pkg/tangdown"})
	}
	if gc.Flags.NeedsTime {
		specs = append(specs, importSpec{Path: "time"})
	}
	return append(specs, buildAliasImports(gc.Doc, gc.Imports)...)
}
