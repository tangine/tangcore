//ff:func feature=tango type=parser control=sequence
//ff:what TestRenderArgArrayKo — source-order array rendering, the empty array, and the named-element and value errors
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestRenderArgArrayKo checks that renderArgArrayKo keeps source order with ", "
// separators, renders no elements as '[]', and rejects a named element and
// propagates a value error.
func TestRenderArgArrayKo(t *testing.T) {
	got, err := renderArgArrayKo([]ast.DoArg{{Kind: ast.NumberArg, Value: "1"}, {Kind: ast.CtxArg, Value: "a", Sub: "b"}, {Kind: ast.ArrayArg}})
	if err != nil || got != "[1, 맥락[\"a\"][\"b\"], []]" {
		t.Errorf("got %q, %v", got, err)
	}
	if got, err := renderArgArrayKo(nil); err != nil || got != "[]" {
		t.Errorf("empty = %q, %v", got, err)
	}
	if _, err := renderArgArrayKo([]ast.DoArg{{Kind: ast.NumberArg, Value: "x"}}); err == nil {
		t.Error("expected error")
	}
	if _, err := renderArgArrayKo([]ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "1"}}); err == nil {
		t.Error("named element: expected error")
	}
}
