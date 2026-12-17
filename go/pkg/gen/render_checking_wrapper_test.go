//ff:func feature=tango type=codegen control=sequence dimension=1
//ff:what TestRenderCheckingWrapper — tests renderCheckingWrapper emits the case rule func body (claim verdict, evidence; panic on error)
package gen

import (
	"strings"
	"testing"
)

func TestRenderCheckingWrapper(t *testing.T) {
	var w strings.Builder
	renderCheckingWrapper(&w, "checkOrderWrapper", "targetCase")
	out := w.String()

	want := "func checkOrderWrapper(ctx toulmin.Context, backing toulmin.Backing) (float64, any) {\n" +
		"\tv, results, err := tangoCaseVerdict(targetCaseGraph, ctx)\n" +
		"\tif err != nil {\n" +
		"\t\tcollect, _ := toulmin.GoContext(ctx).Value(tangoCaseErrorKey{}).(func(toulmin.Context, string, error) bool)\n" +
		"\t\tif collect != nil && collect(ctx, \"targetCase\", err) {\n" +
		"\t\t\treturn -1, err\n" +
		"\t\t}\n" +
		"\t\tpanic(err) // surfaced by the engine as this rule's Evaluate/Run error\n" +
		"\t}\n" +
		"\treturn v, results\n" +
		"}\n\n"

	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}
