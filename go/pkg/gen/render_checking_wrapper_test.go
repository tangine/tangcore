//ff:func feature=tangdown type=codegen control=sequence dimension=1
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

	want := "// Tangdown case \"targetCase\"\nfunc checkOrderWrapper(ctx tangine.Context, backing tangine.Backing) (float64, any) {\n" +
		"\tv, results, err := tangdownCaseVerdict(targetCaseGraph, ctx)\n" +
		"\tif err != nil {\n" +
		"\t\tcollect, _ := tangine.GoContext(ctx).Value(tangdownCaseErrorKey{}).(func(tangine.Context, string, error) bool)\n" +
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
