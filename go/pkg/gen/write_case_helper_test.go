//ff:func feature=tango type=codegen control=sequence
//ff:what TestWriteCaseHelper — tests writeCaseHelper emits the tangoCaseVerdict helper source
package gen

import (
	"strings"
	"testing"
)

func TestWriteCaseHelper(t *testing.T) {
	var w strings.Builder
	writeCaseHelper(&w, false)
	got := w.String()
	if !strings.Contains(got, "func tangoCaseVerdict(g *toulmin.Graph, ctx toulmin.Context) (float64, []toulmin.EvalResult, error) {") {
		t.Errorf("expected helper function signature, got %q", got)
	}
	if !strings.Contains(got, "v := -1.0") {
		t.Errorf("expected verdict check, got %q", got)
	}
}
