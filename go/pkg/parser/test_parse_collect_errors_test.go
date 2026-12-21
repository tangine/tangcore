//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseCollectErrors — B9: item errors from every section are reported together in line order, never at line 0, and a leading BOM is ignored
package parser

import (
	"strings"
	"testing"
)

// TestParseCollectErrors covers B9: the parser no longer stops at the first
// bad item — it reports one "t.md:N: …" line per problem, sorted by line —
// a removed rule form points at its own line,
// and a UTF-8 BOM before the first header is ignored.
func TestParseCollectErrors(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `t` of `p`\n\n" +
		"## tangdown:Rules\n- `r1` when\n- `r2` when\n  - either\n- `r3` when any of `xs` as `x` satisfies\n* stray\n\n" +
		"## tangdown:Cases\n- in case of `c`\n  1. `a` is a general rule\n  2. bogus statement\n  3. `` is required\n\n" +
		"## tangdown:Provides\n- provides `p`\n"
	_, err := ParseSource(src, "t.md")
	if err == nil {
		t.Fatal("expected collected errors, got nil")
	}
	want := []string{"t.md:5: the expression rule form", "t.md:6: the expression rule form",
		"t.md:8: the expression rule form", "t.md:9: unreadable line", "t.md:14: unrecognized case statement",
		"t.md:15: invalid name", "t.md:18: provides `p` needs at least one nested item"}
	got := strings.Split(err.Error(), "\n")
	if len(got) != len(want) {
		t.Fatalf("expected %d error lines, got %d:\n%v", len(want), len(got), err)
	}
	for i, w := range want {
		if !strings.HasPrefix(got[i], w) {
			t.Errorf("line %d: expected prefix %q, got %q", i, w, got[i])
		}
	}
	for _, tc := range []parseErrorCase{
		{"bom before subject", "\uFEFF## tangdown:Subject\n- this document is `t` of `p`\n\n## tangdown:Cases\n- in case of `c`\n", 0, ""},
		{"bom keeps line numbers", "\uFEFF## tangdown:Subject\n- this document is `t` of `p`\n\n## tangdown:Cases\n- in case of `c`\n  1. bogus\n", 6, "unrecognized case statement"},
	} {
		t.Run(tc.name, func(t *testing.T) { checkParseErrorCase(t, tc) })
	}
}
