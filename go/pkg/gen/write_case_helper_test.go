//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestWriteCaseHelper — tests writeCaseHelper emits the tangdownCaseVerdict helper source
package gen

import (
	"strings"
	"testing"
)

func TestWriteCaseHelper(t *testing.T) {
	var w strings.Builder
	writeCaseHelper(&w, false)
	got := w.String()
	if !strings.Contains(got, "func tangdownCaseVerdict(g *tangine.Graph, ctx tangine.Context) (float64, any, error) {") {
		t.Errorf("expected helper function signature, got %q", got)
	}
	if !strings.Contains(got, "return g.Evaluate(ctx)") || strings.Contains(got, "r.Verdict >") {
		t.Errorf("expected verdict check, got %q", got)
	}
}
