//ff:func feature=tango type=parser control=sequence
//ff:what TestRenderDoArgsKo — source-order object rendering, the empty object, and the unnamed-field and value errors
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestRenderDoArgsKo checks that renderDoArgsKo keeps source order with ", "
// separators, renders no fields as '{}', and rejects an unnamed field and
// propagates a value error.
func TestRenderDoArgsKo(t *testing.T) {
	got, err := renderDoArgsKo([]ast.DoArg{{Name: "b", Kind: ast.NumberArg, Value: "1"}, {Name: "a", Kind: ast.CtxArg, Value: "a"}})
	if err != nil || got != "{b: 1, a: 맥락[\"a\"]}" {
		t.Errorf("got %q, %v", got, err)
	}
	if got, err := renderDoArgsKo(nil); err != nil || got != "{}" {
		t.Errorf("empty = %q, %v", got, err)
	}
	if _, err := renderDoArgsKo([]ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "x"}}); err == nil {
		t.Error("expected error")
	}
	if _, err := renderDoArgsKo([]ast.DoArg{{Kind: ast.NumberArg, Value: "1"}}); err == nil {
		t.Error("unnamed field: expected error")
	}
}
