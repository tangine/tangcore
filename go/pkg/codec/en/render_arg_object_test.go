//ff:func feature=tango type=parser control=sequence
//ff:what TestRenderArgObject — empty and filled objects, and the unnamed-field and bad-value errors
package en

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestRenderArgObject checks "{}", fields in source order, and that an unnamed
// field and an unrenderable value are errors.
func TestRenderArgObject(t *testing.T) {
	if got, err := renderArgObject(nil); err != nil || got != "{}" {
		t.Errorf("empty = %q, %v", got, err)
	}
	fields := []ast.DoArg{{Name: "b", Kind: ast.NumberArg, Value: "2"}, {Name: "a-c", Kind: ast.ArrayArg}}
	if got, err := renderArgObject(fields); err != nil || got != "{b: 2, a-c: []}" {
		t.Errorf("fields = %q, %v", got, err)
	}
	if _, err := renderArgObject([]ast.DoArg{{Kind: ast.NumberArg, Value: "2"}}); err == nil {
		t.Error("unnamed field: expected error")
	}
	if _, err := renderArgObject([]ast.DoArg{{Name: "a", Kind: "bool"}}); err == nil {
		t.Error("bad value: expected error")
	}
}
