//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestBuildMemoWrappers — renders every memo wrapper in name order; none for an empty map

//go:build ignore

package gen

import (
	"strings"
	"testing"
)

func TestBuildMemoWrappers(t *testing.T) {
	var w strings.Builder
	buildMemoWrappers(&w, &genContext{Memo: map[string]string{"z.F": "tangdownRuleZF", "a.G": "tangdownRuleAG"}})
	out := w.String()
	ag, zf := strings.Index(out, "func tangdownRuleAG("), strings.Index(out, "func tangdownRuleZF(")
	if ag < 0 || zf < 0 || ag > zf || !strings.Contains(out, "tangdownMemo(ctx, specs, a.G)") || !strings.Contains(out, "tangdownMemo(ctx, specs, z.F)") {
		t.Errorf("unexpected output:\n%s", out)
	}
	w.Reset()
	buildMemoWrappers(&w, &genContext{})
	if w.Len() != 0 {
		t.Errorf("empty memo: got %q", w.String())
	}
}
