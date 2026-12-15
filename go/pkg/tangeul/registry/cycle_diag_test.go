//ff:func feature=tango type=validator control=sequence
//ff:what TestCycleDiag — a cycle spanning documents is reported at its first checked-package case; a one-document or foreign cycle is not
package registry

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestCycleDiag(t *testing.T) {
	a, b := &packageDoc{Path: "lib/a.md"}, &packageDoc{Path: "app/b.md"}
	g := &checkingGraph{Vertices: map[string]caseVertex{
		"a1": {Label: "lib/a.md#a1", Path: "lib/a.md", At: ast.Span{Line: 1}, Doc: a},
		"a2": {Label: "lib/a.md#a2", Path: "lib/a.md", At: ast.Span{Line: 2}, Doc: a},
		"b1": {Label: "app/b.md#b1", Path: "app/b.md", At: ast.Span{Line: 5}, Doc: b, Root: true},
		"b2": {Label: "app/b.md#b2", Path: "app/b.md", At: ast.Span{Line: 6}, Doc: b, Root: true},
	}}
	d, ok := cycleDiag(g, []string{"a1", "b1", "b2", "a1"})
	if !ok || d.Code != diag.CodeCycle || d.Path != "app/b.md" || d.Pos.Line != 5 || !strings.Contains(d.Message, `"lib/a.md#a1" -> "app/b.md#b1"`) {
		t.Fatalf("spanning cycle: %+v, %v", d, ok)
	}
	if _, ok := cycleDiag(g, []string{"a1", "a2", "a1"}); ok {
		t.Fatal("a one-document cycle must be left to the single-document rule")
	}
	g.Vertices["c1"] = caseVertex{Label: "other/c.md#c1", Doc: &packageDoc{}}
	if _, ok := cycleDiag(g, []string{"a1", "c1", "a1"}); ok {
		t.Fatal("a cycle touching no checked-package case must not be reported")
	}
}
