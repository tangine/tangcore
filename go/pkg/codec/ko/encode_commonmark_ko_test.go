//ff:func feature=tangdown type=parser control=sequence
//ff:what TestEncodeCommonMarkKo — KO Encode follows the EN parser on indented headers, inline ```x```, and struck numbering
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestEncodeCommonMarkKo(t *testing.T) {
	head := "## tangdown:주제\n- 이 문서는 `p` 의 `x` 이다\n\n"
	cases := "## tangdown:사안\n- `c` 의 경우에\n  1. `a` 는 일반 규칙이다\n"
	_, err := KoCodec{}.Encode([]byte(head+cases+"    ## tangdown:업무\n"), "t.md")
	if l, _ := diag.FromError(err); len(l) != 1 || l[0].Code != diag.CodeSectionHeader {
		t.Errorf("indented header: %v", err)
	}
	d, err := KoCodec{}.Encode([]byte("```x```\n\n"+head+cases), "t.md")
	if err != nil || len(d.AST.Cases) != 1 {
		t.Errorf("inline ```x``` hid the 사안 section: %v", err)
	}
	struck := "## tangdown:사안\n- `c` 의 경우에\n  1. `a` 는 일반 규칙이다\n  2. ~~`b` 는 일반 규칙이다~~\n  3. `d` 는 일반 규칙이다\n"
	_, err = KoCodec{}.Encode([]byte(head+struck), "t.md")
	if l, _ := diag.FromError(err); len(l) != 1 || l[0].Code != diag.CodeListNumber || l[0].Pos.Line != 8 {
		t.Errorf("struck item took a number: %v", err)
	}
}
