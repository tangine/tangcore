//ff:func feature=tango type=codegen control=sequence
//ff:what TestWriteDoBody — steps in order, a require as a Required check, one judgment per case, once keys by do index, trailing return nil, no memo scope
package gen

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestWriteDoBody(t *testing.T) {
	var w strings.Builder
	reqs := []ast.Require{{Field: "id", Line: 1}}
	execs := []ast.Exec{
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "a"}, Node: "c", Line: 2},
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "b"}, Node: "c", Unless: true, Once: true, Line: 3},
	}
	writeDoBody(&w, "s", "owner", orderBodySteps(reqs, execs))
	out := w.String()
	if !strings.HasPrefix(out, "\tif err := tango.Required(ctx, \"id\"); err != nil {") {
		t.Errorf("require not first: %q", out)
	}
	if n := strings.Count(out, "tangoCaseVerdict(cGraph, ctx)"); n != 1 {
		t.Errorf("case c judged %d times, want 1: %q", n, out)
	}
	if !strings.Contains(out, `"once:s.owner#1"`) || !strings.Contains(out, "if cVerdict <= 0 {") {
		t.Errorf("unless once step missing: %q", out)
	}
	if !strings.HasSuffix(out, "\treturn nil\n") {
		t.Errorf("missing trailing return nil: %q", out)
	}
	if strings.Contains(out, "tangoMemo") {
		t.Errorf("unexpected memo scope: %q", out)
	}
}
