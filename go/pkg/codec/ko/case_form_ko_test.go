//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestCaseFormKo — every sentence-final keyword selects its 사안 statement form; anything else is no form
package ko

import (
	"testing"
)

func TestCaseFormKo(t *testing.T) {
	cases := map[string]string{
		"`X` 는 일반 규칙이다":             "node",
		"`Y` 면 `X` 무효다":             "attack",
		"`Y` 면 `X` 를 0.5의 세기로 공격한다": "force",
		"`A` > `B` > `C` 순서로 배제한다":  "chain",
		"`X` 면 `Y` 배제한다":            "supersede",
		"`f` 는 필수다, 타입 `a`.`T`":     "require",
		"`F` 한다":                    "exec",
		"아무 말":                      "",
		"`f` 는 \"필수다\"":             "",
	}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if got := caseFormKo(toks); got != want {
			t.Errorf("caseFormKo(%q) = %q, want %q", in, got, want)
		}
	}
}
