//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what fixedImportNames — the non-See import names gen may bind for doc (toulmin, tango, time)
package validate

import (
	"sort"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// fixedImportNames returns, sorted, a superset of the standard and toolchain
// import names gen binds for doc: toulmin and tango always, time when an
// `every` trigger exists. Over-approximating only forbids a few more names; it
// never lets a real collision through.
func fixedImportNames(doc *ast.Document) []string {
	set := map[string]bool{"toulmin": true, "tango": true}
	for _, in := range doc.Internals {
		if in.Kind == ast.EveryTick {
			set["time"] = true
		}
	}
	names := make([]string, 0, len(set))
	for n := range set {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
