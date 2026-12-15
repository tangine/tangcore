//ff:func feature=tango type=parser control=sequence
//ff:what TestParseHostRuleKo — Korean Rules host declaration owns using and criteria
package ko

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestParseHostRuleKo(t *testing.T) {
	rule, err := ruleItemKo(scan.Item{Text: "`시도 소진` 은 `최대 시도` 를 기준으로 하는 `시도 기록` 을 근거로 하는 `래칫`.`triesExhausted` 쓰는 규칙이다", No: 3}, "t.md")
	if err != nil {
		t.Fatal(err)
	}
	if rule.Using == nil || rule.Using.Alias != "래칫" || rule.Using.Name != "triesExhausted" || len(rule.With) != 1 || rule.With[0] != "최대 시도" || len(rule.Grounds) != 1 || rule.Grounds[0] != "시도 기록" {
		t.Fatalf("rule=%+v", rule)
	}
	plain, ok, err := parseHostRuleKo(scan.Item{Text: "`예외 고객` 은 `은행`.`isVip` 쓰는 규칙이다", No: 4}, "t.md")
	if !ok || err != nil || plain.Using == nil || len(plain.Grounds) != 0 {
		t.Fatalf("plain host rule: %+v ok=%v err=%v", plain, ok, err)
	}
	grounded, ok, err := parseHostRuleKo(scan.Item{Text: "`동결` 은 `원문` 을 근거로 하는 `은행`.`isFrozen` 쓰는 규칙이다", No: 5}, "t.md")
	if !ok || err != nil || len(grounded.Grounds) != 1 {
		t.Fatalf("grounded host rule: %+v ok=%v err=%v", grounded, ok, err)
	}
	kids := []scan.Item{{Text: "`x` 이면", No: 6}}
	if _, ok, err := parseHostRuleKo(scan.Item{Text: "`예외 고객` 은 `은행`.`isVip` 쓰는 규칙이다", No: 5, Children: kids}, "t.md"); !ok || err == nil {
		t.Fatalf("ok=%v err=%v, want error for nested items under a host rule", ok, err)
	}
	// Grounds after a weight are consumed by the late ground clause, then the weight is rejected.
	if _, ok, err := parseHostRuleKo(scan.Item{Text: "`예외 고객` 은 가중치 0.5 의 `원문` 을 근거로 하는 `은행`.`isVip` 쓰는 규칙이다", No: 7}, "t.md"); !ok || err == nil || !strings.Contains(err.Error(), "weight and level") {
		t.Fatalf("ok=%v err=%v, want the weight rejected", ok, err)
	}
}
