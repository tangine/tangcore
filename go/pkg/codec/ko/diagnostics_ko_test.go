//ff:func feature=tangdown type=parser control=sequence
//ff:what TestDiagnosticsKo — KO Encode errors are a located diag.List with the same TGP codes as the EN parser
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestDiagnosticsKo(t *testing.T) {
	_, err := KoCodec{}.Encode([]byte("## tangdown:모름\n"), "a.md")
	l, ok := diag.FromError(err)
	if !ok || len(l) != 1 || l[0].Code != diag.CodeUnknownSection || l[0].Pos.Col != 1 {
		t.Fatalf("section error: %#v", l)
	}
	src := "## tangdown:주제\n- 이 문서는 `p` 의 `x` 이다\n\n## tangdown:사안\n- `c` 의 경우에\n  1. `a` 는 일반 규칙이다\n  1. `b` 는 일반 규칙이다\n"
	_, err = KoCodec{}.Encode([]byte(src), "a.md")
	l, ok = diag.FromError(err)
	if !ok || len(l) != 1 || l[0].Code != diag.CodeListNumber || l[0].Pos.Line != 7 || l[0].Pos.Col != 6 {
		t.Fatalf("item error: %#v", l)
	}
	if l.Error() != err.Error() {
		t.Fatal("list text must equal the error text")
	}
}
