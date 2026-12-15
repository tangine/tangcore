//ff:func feature=tango type=parser control=sequence
//ff:what TestRenderArgArray — empty and filled arrays, and the named-element and bad-value errors
package en

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestRenderArgArray checks "[]", elements in source order, and that a named
// element and an unrenderable value are errors.
func TestRenderArgArray(t *testing.T) {
	if got, err := renderArgArray(nil); err != nil || got != "[]" {
		t.Errorf("empty = %q, %v", got, err)
	}
	elems := []ast.DoArg{{Kind: ast.NumberArg, Value: "2"}, {Kind: ast.CtxArg, Value: "k"}}
	if got, err := renderArgArray(elems); err != nil || got != "[2, ctx[\"k\"]]" {
		t.Errorf("elems = %q, %v", got, err)
	}
	if _, err := renderArgArray([]ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "2"}}); err == nil {
		t.Error("named element: expected error")
	}
	if _, err := renderArgArray([]ast.DoArg{{Kind: "bool"}}); err == nil {
		t.Error("bad value: expected error")
	}
}
