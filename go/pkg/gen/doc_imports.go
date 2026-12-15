//ff:func feature=tango type=codegen control=sequence
//ff:what docImports — the imports a document's own declarations use (no shared helper)
package gen

// docImports returns the imports the document's own declarations use: the
// always-present toulmin runtime, the tango runtime (is-required checks, once
// guards), time (every tickers), and every See alias the document uses (TANGO-package
// aliases by gc.Imports). The shared helpers' imports are helperImports.
func docImports(gc *genContext) []importSpec {
	specs := []importSpec{{Alias: "toulmin", Path: "github.com/toulminhq/toulmin/go/pkg/toulmin"}}
	if gc.Flags.NeedsTango {
		specs = append(specs, importSpec{Alias: "tango", Path: "github.com/toulminhq/tangocore/go/pkg/tango"})
	}
	if gc.Flags.NeedsTime {
		specs = append(specs, importSpec{Path: "time"})
	}
	return append(specs, buildAliasImports(gc.Doc, gc.Imports)...)
}
