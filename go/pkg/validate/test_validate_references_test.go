//ff:func feature=tangdown type=validator control=sequence
//ff:what TestValidateReferences — ValidateReferences collects every dangling reference with its line, and nothing else
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/parser"
)

// TestValidateReferences pins B9's validate half: only the reference checks
// run (a cycle is not reported), all dangling references
// come back together, each at its source line, in line order.
func TestValidateReferences(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `x` of `p`\n\n## tangdown:Cases\n" +
		"- in case of `c1`\n  1. `a` is a general rule checking `nope`\n  2. don't `a` when `ghost`\n" +
		"  3. `a` supersedes `phantom`\n" +
		"- in case of `c2`\n  1. `b` is a general rule using `z`.`isB`\n\n" +
		"## tangdown:Provides\n- provides `e`\n  1. do `q`.`back` when `c1`\n  2. do `f` when `missing`\n"
	doc, err := parser.ParseSource(src, "r.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	got := ValidateReferences(doc)
	want := "r.md:6: case \"c1\": node \"a\" checking target case \"nope\" does not exist\n" +
		"r.md:7: case \"c1\": don't attacker \"ghost\" is not a registered node\n" +
		"r.md:8: case \"c1\": supersedes target \"phantom\" is not a registered node\n" +
		"r.md:10: case \"c2\": node \"b\" uses undeclared package alias \"z\"\n" +
		"r.md:14: provides \"e\": do references undeclared package alias \"q\"\n" +
		"r.md:15: provides \"e\": do condition case \"missing\" does not exist"
	if got == nil || got.Error() != want {
		t.Fatalf("ValidateReferences =\n%v\nwant\n%s", got, want)
	}
	clean, _ := parser.ParseSource("## tangdown:Subject\n- this document is `x` of `p`\n\n## tangdown:Rules\n- `r` uses `f`\n\n"+
		"## tangdown:Cases\n- in case of `c1`\n  1. `a` is a general rule checking `c1`\n", "ok.md")
	if err := ValidateReferences(clean); err != nil {
		t.Fatalf("a checking self-cycle is not a reference error: %v", err)
	}
	if Validate(clean) == nil {
		t.Fatal("Validate must still report it")
	}
}
