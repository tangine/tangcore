//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRenderDoInto — no outputs, one and several outputs, and the unnamed-output and bad-key errors
package en

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestRenderDoInto checks "" without outputs, the into {…} block in source
// order with one- and two-level paths, and that an output without a name or
// with an unrenderable key is an error.
func TestRenderDoInto(t *testing.T) {
	if got, err := renderDoInto(nil); err != nil || got != "" {
		t.Errorf("none = %q, %v", got, err)
	}
	outs := []ast.DoOutput{{Key: "mt", Name: "token"}, {Key: "mt", Sub: "hash", Name: "hash"}}
	if got, err := renderDoInto(outs); err != nil || got != " into {token: ctx[\"mt\"], hash: ctx[\"mt\"][\"hash\"]}" {
		t.Errorf("outs = %q, %v", got, err)
	}
	if _, err := renderDoInto([]ast.DoOutput{{Key: "k"}}); err == nil {
		t.Error("unnamed output: expected error")
	}
	if _, err := renderDoInto([]ast.DoOutput{{Key: "", Name: "n"}}); err == nil {
		t.Error("empty key: expected error")
	}
}
