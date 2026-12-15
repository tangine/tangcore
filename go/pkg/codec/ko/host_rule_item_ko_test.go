//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestHostRuleItemKo — host declarations by pattern; ownership, nesting, and malformed declarations are coded errors
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestHostRuleItemKo(t *testing.T) {
	src := "`비밀번호 맞음` 은 {password-hash: 맥락[\"user\"][\"password-hash\"], claims: {id: 맥락[\"u\"][\"id\"]}, items: [{a: 맥락[\"x\"]}, 맥락[\"y\"][\"z\"]]} 을 기준으로 하는 `auth`.`Verify` 쓰는 규칙이다"
	r, ok, err := hostRuleItemKo(scan.Item{Text: src, No: 1}, "t.md")
	if !ok || err != nil || r.Using.Alias != "auth" || len(r.Args) != 3 || r.Args[0].Name != "password-hash" || r.Args[1].Items[0].Sub != "id" {
		t.Fatalf("got %+v ok=%v err=%v", r, ok, err)
	}
	for _, text := range []string{"`n` 이면 `m` 이다", "`n 규칙이다"} {
		if _, ok, err := hostRuleItemKo(scan.Item{Text: text}, "t.md"); ok || err != nil {
			t.Errorf("%q: ok=%v err=%v, want passthrough", text, ok, err)
		}
	}
	bad := []struct {
		it   scan.Item
		code string
	}{
		{scan.Item{Text: "`n` 은 그냥 규칙이다"}, diag.CodeSyntax},
		{scan.Item{Text: "`n` 은 `Y` 판정 쓰는 규칙이다"}, diag.CodeOwnership},
		{scan.Item{Text: "`n` 은 가중치 0.5 의 `f` 쓰는 규칙이다"}, diag.CodeOwnership},
		{scan.Item{Text: "`n` 은 실패를 보고하는 `f` 쓰는 규칙이다"}, diag.CodeOwnership},
		{scan.Item{Text: "`n` 은 {} 을 기준으로 하는 `f` 쓰는 규칙이다"}, diag.CodeArgBlock},
		{scan.Item{Text: "`n` 은 `f` 쓰는 규칙이다", Children: []scan.Item{{Text: "x"}}}, diag.CodeNoNestedItems},
	}
	for _, c := range bad {
		if _, ok, err := hostRuleItemKo(c.it, "t.md"); !ok || codeOfKo(err) != c.code {
			t.Errorf("%q: ok=%v err=%v, want %s", c.it.Text, ok, err, c.code)
		}
	}
}
