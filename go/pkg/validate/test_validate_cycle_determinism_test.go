//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestValidateCycleDeterminism — cycle diagnostics are identical across runs and report every independent cycle once
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestValidateCycleDeterminism pins the cycle diagnostics (B4): the same
// document must produce byte-identical Validate output on every run (map
// iteration order must not leak), every independent cycle is reported exactly
// once with its path, and per-case cycles name their case.
func TestValidateCycleDeterminism(t *testing.T) {
	head := "## tangdown:Subject\n- this document is `t` of `p`\n\n## tangdown:See\n- see `m` from `x/m`\n\n## tangdown:Cases\n"
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "three-node attack cycle names its case",
			src: head +
				"- in case of `c1`\n  1. `a` is a general rule using `m`.`isA`\n  2. `b` is a counter rule using `m`.`isB`\n" +
				"  3. `k` is an except rule using `m`.`isK`\n" +
				"  4. don't `a` when `b`\n  5. don't `b` when `k`\n  6. don't `k` when `a`\n",
			want: "cyc.md:9: case \"c1\": don't cycle detected at \"a\": \"a\" -> \"k\" -> \"b\" -> \"a\"",
		},
		{
			name: "supersede cycle names its case",
			src: head +
				"- in case of `c1`\n  1. `a` is a general rule using `m`.`isA`\n  2. `b` is a counter rule using `m`.`isB`\n" +
				"  3. `a` supersedes `b`\n  4. `b` supersedes `a`\n  5. don't `a` when `b`\n",
			want: "cyc.md:9: case \"c1\": supersedes cycle detected at \"a\": \"a\" -> \"b\" -> \"a\"",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { assertValidateStable(t, tc.src, "cyc.md", tc.want) })
	}

	// Two independent run cycles: the parsers no longer accept a run inside a
	// case, so this document is built by hand; Validate also rejects each run as
	// a case execution statement, ahead of the cycle diagnostics.
	ref := &ast.Ref{Alias: "m", Name: "isA"}
	runCase := func(name, target string, line int) ast.Case {
		return ast.Case{Name: name, Line: line, Nodes: []ast.Node{{Name: "a", Using: ref, Line: line + 1}},
			Execs: []ast.Exec{{Kind: ast.RunExec, Case: target, Node: "a", Line: line + 2}}}
	}
	doc := &ast.Document{Path: "cyc.md", Package: "p", Subject: "t", Sees: []ast.See{{Alias: "m", Package: "x/m", Line: 5}},
		Cases: []ast.Case{runCase("c1", "c2", 8), runCase("c2", "c1", 11), runCase("d1", "d2", 14), runCase("d2", "d1", 17)}}
	want := "cyc.md:10: case \"c1\": a case only judges; run statements are not allowed in a case (write do in a provides body)\n" +
		"cyc.md:13: case \"c2\": a case only judges; run statements are not allowed in a case (write do in a provides body)\n" +
		"cyc.md:16: case \"d1\": a case only judges; run statements are not allowed in a case (write do in a provides body)\n" +
		"cyc.md:19: case \"d2\": a case only judges; run statements are not allowed in a case (write do in a provides body)\n" +
		"cyc.md:8: run cycle detected at \"c1\": \"c1\" -> \"c2\" -> \"c1\"\n" +
		"cyc.md:14: run cycle detected at \"d1\": \"d1\" -> \"d2\" -> \"d1\""
	for i := 0; i < 50; i++ {
		if got := Validate(doc); got == nil || got.Error() != want {
			t.Fatalf("run cycles, run %d: Validate =\n%v\nwant\n%s", i, got, want)
		}
	}
}
