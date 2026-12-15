//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestBodyDoKo — a body do statement parses; 진행한다·판정한다, 되돌린다, unrecognized and malformed items are errors carrying the owner prefix
package ko

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestBodyDoKo checks bodyDoKo: conditional and unconditional do statements
// parse into a DoExec, and every rejected item reports its line and the owner
// prefix (a malformed do or run statement reports the parser's own error).
func TestBodyDoKo(t *testing.T) {
	for _, text := range []string{"`c` 이 아니면 `f` 한다", "`f` 한다"} {
		ex, err := bodyDoKo(scan.Item{Text: text, No: 1}, `업무 "e"`, "t.md")
		if err != nil || ex.Kind != ast.DoExec || ex.Func.Name != "f" {
			t.Errorf("%q: got %+v, %v", text, ex, err)
		}
	}
	cases := []struct {
		text, want string
	}{
		{"`c` 진행한다", `t.md:2: 내부 1행: 진행한다·판정한다는 본문에서 받지 않는다 — do 문장의 조건에 사안 이름을 쓴다`},
		{"`c` 판정한다", `t.md:2: 내부 1행: 진행한다·판정한다는 본문에서 받지 않는다`},
		{"`c` 면 `f` 로 되돌린다", `t.md:2: 내부 1행: 되돌린다는 본문에서 받지 않는다`},
		{"아무 말", `t.md:2: 내부 1행: 알 수 없는 문장: "아무 말"`},
		{"`c` 면 한다", "t.md:2: expected function reference"},
		{"진행한다", "t.md:2: "},
	}
	for _, c := range cases {
		_, err := bodyDoKo(scan.Item{Text: c.text, No: 2}, "내부 1행", "t.md")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: err = %v, want %q", c.text, err, c.want)
		}
	}
}
