//ff:func feature=tangdown type=codegen control=sequence
//ff:what TestRenderMemoWrapper — tests renderMemoWrapper writes a named rule func calling tangdownMemo on the selector

//go:build ignore

package gen

import (
	"strings"
	"testing"
)

func TestRenderMemoWrapper(t *testing.T) {
	var w strings.Builder
	renderMemoWrapper(&w, "tangdownRuleAuthVerify", "auth.Verify")
	want := "// tangdownRuleAuthVerify evaluates auth.Verify at most once per execution for the same backing.\n" +
		"func tangdownRuleAuthVerify(ctx tangine.Context, backing tangine.Backing) (float64, any) {\n" +
		"\treturn tangdownMemo(ctx, backing, auth.Verify)\n}\n\n"
	if got := w.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
