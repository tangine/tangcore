//ff:func feature=tangdown type=parser control=sequence
//ff:what TestRenderStmtSupersede — RenderStmt renders a case supersede slot back to its surface sentence
package en

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

func TestRenderStmtSupersede(t *testing.T) {
	src := []byte("## tangdown:Subject\n- this document is `x` of `p`\n\n## tangdown:Cases\n- in case of `c`\n" +
		"  1. `A` is a general rule\n  2. `B` is a counter rule\n  3. `A` supersedes `B`\n")
	d, err := (ENCodec{}).Encode(src, "t.md")
	if err != nil {
		t.Fatal(err)
	}
	got, err := (ENCodec{}).RenderStmt(d, doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0, 4, 0}})
	if err != nil || got != "`A` supersedes `B`" {
		t.Fatalf("RenderStmt = %q, %v", got, err)
	}
}
