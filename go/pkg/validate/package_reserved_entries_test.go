//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestPackageReservedEntries — keywords, predeclared names, imports and helpers are all reserved at line 0
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestPackageReservedEntries(t *testing.T) {
	got := packageReservedEntries(&ast.Document{Sees: []ast.See{{Alias: "arm"}}})
	owners := map[string]bool{}
	for _, e := range got {
		owners[e.Owner] = e.At.Line == 0
	}
	for _, o := range []string{`Go keyword "type"`, `predeclared identifier "error"`, `import "tangine"`, `generated helper "tangdownCaseVerdict"`} {
		if !owners[o] {
			t.Errorf("missing reserved %s", o)
		}
	}
}
