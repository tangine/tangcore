//ff:func feature=tangdown type=parser control=sequence
//ff:what TestSupersedeChainDeduplicatesIndividualEdge — a chain plus an explicit duplicate edge keeps all source edges
package parser

import "testing"

func TestSupersedeChainDeduplicatesIndividualEdge(t *testing.T) {
	src := "## tangdown:Subject\n- this document is `x` of `p`\n\n## tangdown:Cases\n- in case of `c`\n" +
		"  1. `A` is a general rule\n  2. `B` is a counter rule\n  3. `C` is an except rule\n" +
		"  4. supersede in order: `A` > `B` > `C`\n  5. `A` supersedes `B`\n"
	doc, err := ParseSource(src, "t.md")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(doc.Cases[0].Supersedes); got != 4 {
		t.Fatalf("source supersedes=%d want=4 (3 expansion + 1 explicit): %+v", got, doc.Cases[0].Supersedes)
	}
}
