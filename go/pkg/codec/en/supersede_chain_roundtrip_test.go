//ff:func feature=tangdown type=parser control=sequence
//ff:what TestSupersedeChainRoundTrip — English codec preserves chain surface while AST contains the closure
package en

import (
	"bytes"
	"testing"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

func TestSupersedeChainRoundTrip(t *testing.T) {
	src := []byte("## tangdown:Subject\n- this document is `x` of `p`\n\n## tangdown:Cases\n- in case of `c`\n  1. `A` is a general rule\n  2. `B` is a counter rule\n  3. `C` is an except rule\n  4. supersede in order: `A` > `B` > `C`\n")
	d, err := (ENCodec{}).Encode(src, "t.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.AST.Cases[0].Supersedes) != 3 {
		t.Fatalf("edges=%+v", d.AST.Cases[0].Supersedes)
	}
	rendered, err := doc.Render(d, ENCodec{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(rendered, src) {
		t.Fatalf("rendered:\n%s", rendered)
	}
}
