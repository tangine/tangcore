//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what TestValidateGoIdents — names gen cannot turn into compilable Go are Validate errors naming both originals and the identifier
package validate

import (
	"fmt"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestValidateGoIdents pins B5: every name gen would turn into Go that does
// not compile (colliding identifiers per scope, nameless names, keywords and
// reserved names, shadowed later references, bad package names) and every
// node with more than one run edge is a Validate error, while ordinary
// Hangul and English documents stay clean.
func TestValidateGoIdents(t *testing.T) {
	sub := "## tangdown:Subject\n- this document is `t` of `p`\n\n"
	see := "## tangdown:See\n- see `m` from `x/m`\n\n"
	cases := []struct{ name, src, want string }{
		{"clean hangul and english", sub + see + "## tangdown:Rules\n- `점수 충분` uses `m`.`isEnough`\n\n## tangdown:Cases\n- in case of `출금 가능`\n  1. `점수 충분` is a general rule\n  2. `order received` is a counter rule using `m`.`isA`\n  3. don't `점수 충분` when `order received`\n\n## tangdown:Provides\n- provides `출금`\n  1. do `m`.`act` when `출금 가능`\n", ""},
		{"english camel collision", sub + see + "## tangdown:Rules\n- `order received` uses `m`.`isA`\n- `orderReceived` uses `m`.`isB`\n\n## tangdown:Cases\n- in case of `c`\n  1. `order received` is a general rule\n  2. `orderReceived` is a counter rule\n  3. don't `order received` when `orderReceived`\n", "id.md:14: case \"c\": node \"orderReceived\" becomes Go identifier \"orderReceived\", colliding with node \"order received\""},
		{"hangul romanization collision", sub + "## tangdown:Cases\n- in case of `각 확인`\n  1. `a` is a general rule\n- in case of `갂 확인`\n  1. `a` is a general rule\n", "id.md:7: case \"갂 확인\" becomes Go identifier \"newGakHwakinGraph\", colliding with case \"각 확인\""},
		{"nameless hanja and emoji", sub + "## tangdown:Cases\n- in case of `出金`\n  1. `😀` is a general rule\n", "id.md:5: case name \"出金\" has no Go identifier: gen keeps only ASCII letters/digits and Hangul syllables, leaving \"_\"\nid.md:6: node name \"😀\" has no Go identifier: gen keeps only ASCII letters/digits and Hangul syllables, leaving \"_\""},
		{"keyword and reserved node names", sub + "## tangdown:Cases\n- in case of `c`\n  1. `type` is a general rule\n  2. `g` is a general rule\n  3. `tangdown` is a general rule\n  4. don't `type` when `g`\n  5. don't `type` when `tangdown`\n", "id.md:6: case \"c\": node \"type\" becomes Go identifier \"type\", colliding with Go keyword \"type\"\nid.md:7: case \"c\": node \"g\" becomes Go identifier \"g\", colliding with generated name \"g\"\nid.md:8: case \"c\": node \"tangdown\" becomes Go identifier \"tangdown\", colliding with generated name \"tangdown\""},
		{"node var shadows later alias", sub + see + "## tangdown:Cases\n- in case of `c`\n  1. `m` is a general rule using `m`.`isA`\n  2. `b` is a counter rule using `m`.`isB`\n  3. don't `m` when `b`\n", "id.md:9: case \"c\": node \"m\" becomes Go variable \"m\", which shadows identifier \"m\" used later in the generated case builder"},
		{"struct field and endpoint collisions", sub + "## tangdown:Definitions\n- `look` means\n  - has `a b` as Text\n  - has `aB` as Text\n\n## tangdown:Cases\n- in case of `c`\n  1. `r` is a general rule\n\n## tangdown:Provides\n- provides `look`\n  1. do `f` when `c`\n", "id.md:14: endpoint \"look\" becomes Go identifier \"Look\", colliding with definition \"look\"\nid.md:7: definition \"look\": field \"aB\" becomes Go identifier \"AB\", colliding with field \"a b\""},
		{"package keyword", "## tangdown:Subject\n- this document is `t` of `type`\n\n## tangdown:Cases\n- in case of `c`\n  1. `r` is a general rule\n", "id.md:2: package name \"type\" is a Go keyword"},
		{"package main", "## tangdown:Subject\n- this document is `t` of `main`\n\n## tangdown:Cases\n- in case of `c`\n  1. `r` is a general rule\n", "id.md:2: package name \"main\" cannot be a generated package: gen writes no func main and needs a named package"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { assertValidateStable(t, tc.src, "id.md", tc.want) })
	}

	// Run edges inside a case: the parsers no longer accept them, so these
	// documents are built by hand; Validate also rejects each run as a case
	// execution statement, ahead of the identifier diagnostics.
	isA := &ast.Ref{Alias: "m", Name: "isA"}
	node := func(name string, line int) []ast.Node { return []ast.Node{{Name: name, Using: isA, Line: line}} }
	run := func(target, on string, line int) ast.Exec {
		return ast.Exec{Kind: ast.RunExec, Case: target, Node: on, Line: line}
	}
	rejected := func(line int, c string) string {
		return fmt.Sprintf("id.md:%d: case %q: a case only judges; run statements are not allowed in a case (write do in a provides body)\n", line, c)
	}
	built := []struct {
		name  string
		cases []ast.Case
		want  string
	}{
		{"node var shadows later run graph", []ast.Case{
			{Name: "x", Line: 8, Nodes: node("a", 9)},
			{Name: "y", Line: 10, Nodes: node("x graph", 11), Execs: []ast.Exec{run("x", "x graph", 12)}},
		}, rejected(12, "y") + "id.md:11: case \"y\": node \"x graph\" becomes Go variable \"xGraph\", which shadows identifier \"xGraph\" used later in the generated case builder"},
		{"two runs on one node", []ast.Case{
			{Name: "c1", Line: 8, Nodes: node("a", 9), Execs: []ast.Exec{run("c2", "a", 10), run("c3", "a", 11)}},
			{Name: "c2", Line: 12, Nodes: node("a", 13)},
			{Name: "c3", Line: 14, Nodes: node("a", 15)},
		}, rejected(10, "c1") + rejected(11, "c1") + "id.md:11: case \"c1\": node \"a\" already runs case \"c2\"; a node can run at most one case (split the trigger node to also run \"c3\")"},
	}
	for i := 0; i < 50*len(built); i++ { // every document 50 times, to catch map-order nondeterminism
		tc := built[i%len(built)]
		doc := &ast.Document{Path: "id.md", Package: "p", Subject: "t", Sees: []ast.See{{Alias: "m", Package: "x/m", Line: 5}}, Cases: tc.cases}
		if got := Validate(doc); got == nil || got.Error() != tc.want {
			t.Fatalf("%s, run %d: Validate =\n%v\nwant\n%s", tc.name, i/len(built), got, tc.want)
		}
	}
}
