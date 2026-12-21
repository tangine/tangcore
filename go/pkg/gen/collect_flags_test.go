//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestCollectFlags — tests collectFlags aggregates the document flag scans
package gen

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCollectFlags(t *testing.T) {
	t.Run("all false", func(t *testing.T) {
		flags := collectFlags(&ast.Document{})
		if flags != (genFlags{}) {
			t.Errorf("expected zero flags for an empty document, got %+v", flags)
		}
	})

	t.Run("nested do argument ctx ref needs no helper", func(t *testing.T) {
		doc := &ast.Document{Provides: []ast.Endpoint{{Execs: []ast.Exec{{Kind: ast.DoExec,
			Args: []ast.DoArg{{Name: "o", Kind: ast.ObjectArg, Items: []ast.DoArg{{Name: "k", Kind: ast.CtxArg, Value: "k"}}}}}}}}}
		if flags := collectFlags(doc); flags != (genFlags{}) {
			t.Errorf("expected no flags (tangine.CtxRef needs no helper), got %+v", flags)
		}
	})

	t.Run("host rule needs no helper", func(t *testing.T) {
		doc := &ast.Document{Rules: []ast.InlineRule{{Name: "r1", Using: &ast.Ref{Alias: "a", Name: "F"}}}}
		if flags := collectFlags(doc); flags != (genFlags{}) {
			t.Errorf("expected no flags for a host rule, got %+v", flags)
		}
	})
}
