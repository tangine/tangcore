//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRenderDoOutputsKo — one/many entries in source order, and the unnamed-entry and bad-key errors
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestRenderDoOutputsKo checks that renderDoOutputsKo renders entries as
// '{name: 맥락["k"], …}' in source order (two-level paths included), and that an
// entry without a name or with an unrenderable key is an error.
func TestRenderDoOutputsKo(t *testing.T) {
	got, err := renderDoOutputsKo([]ast.DoOutput{{Key: "mt", Name: "token"}, {Key: "user", Sub: "mt-hash", Name: "token-hash"}})
	if err != nil || got != "{token: 맥락[\"mt\"], token-hash: 맥락[\"user\"][\"mt-hash\"]}" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := renderDoOutputsKo([]ast.DoOutput{{Key: "k"}}); err == nil {
		t.Error("unnamed entry: expected error")
	}
	if _, err := renderDoOutputsKo([]ast.DoOutput{{Key: "", Name: "n"}}); err == nil {
		t.Error("empty key: expected error")
	}
}
