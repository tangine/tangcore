//ff:func feature=tango type=util control=sequence
//ff:what TestLoadCycleDiag — a load cycle is TGV-032 at the closing See, naming the chain back to its start
package registry

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestLoadCycleDiag(t *testing.T) {
	chain := []*tangoPackage{{Dir: "a"}, {Dir: "b"}}
	d := &packageDoc{Path: "b/b.md"}
	got := loadCycleDiag(chain, d, ast.See{Alias: "back", Package: "../a", Line: 6})
	if got.Code != diag.CodePackageLoad || got.Path != "b/b.md" || got.Pos.Line != 6 || !strings.Contains(got.Message, `"a" -> "b" -> "a"`) {
		t.Fatalf("diag = %+v", got)
	}
}
