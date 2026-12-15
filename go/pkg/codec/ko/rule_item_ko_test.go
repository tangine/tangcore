//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestRuleItemKo — 규칙 entries: host declarations parse; the removed condition rule is TGP-020; anything else is TGP-013/TGP-014
package ko

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestRuleItemKo(t *testing.T) {
	r, err := ruleItemKo(scan.Item{Text: "`n` 은 {value: 맥락[\"x\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다"}, "t.md")
	zeroPosKo(&r)
	js, _ := json.Marshal(r)
	if err != nil || !strings.Contains(string(js), `"using":{"alias":"expression","name":"IsNotEmpty"}`) {
		t.Fatalf("host rule: %s err=%v", js, err)
	}
	bad := []struct {
		it   scan.Item
		code string
	}{
		{scan.Item{Text: "`신용점수` 가 650 이상이면 `신용 충분` 이다"}, diag.CodeRemovedForm},
		{scan.Item{Text: "`x` 이면 `n`이다"}, diag.CodeRemovedForm},
		{scan.Item{Text: "`쿠폰들` 중 `c` 가 `c` 의 `최소가격` 이 `기본가` 이하인 것이 있으면 `n` 이다"}, diag.CodeRemovedForm},
		{scan.Item{Text: "`검사`.`isSpam` 가 참이면 `n` 이다"}, diag.CodeRemovedForm},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "`a` 이면"}}}, diag.CodeRemovedForm},
		{scan.Item{Text: "`n` 이다"}, diag.CodeRemovedForm},
		{scan.Item{Text: "`a` 이면 `n` 이다다"}, diag.CodeUnknownStatement},
		{scan.Item{Text: "`n` 은 쓰는 규칙이다"}, diag.CodeSyntax},
		{scan.Item{Text: "`a 이면 `n` 이다"}, diag.CodeSyntax},
	}
	for _, c := range bad {
		if _, err := ruleItemKo(c.it, "t.md"); codeOfKo(err) != c.code {
			t.Errorf("%q: err = %v, want %q", c.it.Text, err, c.code)
		}
	}
}
