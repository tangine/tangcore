//ff:func feature=tango type=codegen control=sequence
//ff:what TestWriteUndoPush — tests writeUndoPush's generated statement
package gen

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestWriteUndoPush(t *testing.T) {
	var w strings.Builder
	writeUndoPush(&w, ast.Exec{Kind: ast.UndoExec, Func: &ast.Ref{Name: "cleanup"}, Node: "node1"})
	got := w.String()
	if !strings.Contains(got, "tango.PushCompensation(t.Ctx(), func() error {") {
		t.Errorf("expected push compensation call, got %q", got)
	}
	if !strings.Contains(got, "return cleanup(t.Ctx(), nil)") {
		t.Errorf("expected cleanup call, got %q", got)
	}
}
