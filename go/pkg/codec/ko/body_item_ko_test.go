//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestBodyItemKo — do forms parse by pattern; S1 misreads, removed forms, and malformed blocks are coded errors
package ko

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestBodyItemKo(t *testing.T) {
	ok := []struct{ in, want string }{
		{"`F` 한다", `"func":{"name":"F"}`},
		{"한번만 `a`.`F` 한다", `"once":true`},
		{"`C` 면 `F` 한다", `"node":"C"`},
		{"`C`이면 `F` 한다", `"node":"C"`},
		{"`C` 가 아니면 `F` 한다", `"unless":true`},
		{"`C` 확신 75% 이상이면 한 번만 `F` 한다", `"certainty":{"op":"at least","percent":75}`},
		{"`C` 확신 75 % 초과면 `F` 한다", `"op":"above"`},
		{"{a: 1}로 `F` 한다", `"args":[{"name":"a","kind":"number","value":"1"}]`},
		{"`F` 해서 {t: 맥락[\"k\"]}에쓴다", `"outputs":[{"key":"k","name":"t"}]`},
		{"{password-hash: 맥락[\"password-hash\"], user-agent: {user-agent: 1}} 로 `auth`.`Issue` 해서 {token-hash: 맥락[\"token-hash\"], user-agent: 맥락[\"u\"][\"user-agent\"]} 에 쓴다",
			`{"name":"user-agent","kind":"object","value":"","items":[{"name":"user-agent","kind":"number","value":"1"}]}],"outputs":[{"key":"token-hash","name":"token-hash"},{"key":"u","sub":"user-agent","name":"user-agent"}]`},
	}
	for _, c := range ok {
		ex, err := bodyItemKo(scan.Item{Text: c.in, No: 1}, "업무", "t.md")
		zeroPosKo(&ex)
		js, _ := json.Marshal(ex)
		if err != nil || !strings.Contains(string(js), c.want) {
			t.Errorf("%q: %s err=%v, want %s", c.in, js, err, c.want)
		}
	}
	bad := []struct{ in, code string }{
		{"`C` 와 `F` 한다", diag.CodeSyntax},
		{"`C` 를 `F` 한다", diag.CodeSyntax},
		{"`C` 도 `F` 한다", diag.CodeSyntax},
		{"`C` 에서 `F` 한다", diag.CodeSyntax},
		{"`C` 의 `F` 한다", diag.CodeSyntax},
		{"`C` `F` 한다", diag.CodeSyntax},
		{"`C` 를 {a: 1} 로 `F` 한다", diag.CodeSyntax},
		{"`x` 로 `F` 한다", diag.CodeArgBlock},
		{"`C` 아니면 `F` 한다", diag.CodeSyntax},
		{"{a: 1} `F` 한다", diag.CodeArgBlock},
		{"`F` {a: 맥락[\"k\"]} 에 쓴다", diag.CodeArgBlock},
		{"`F` 해서 맥락[\"k\"] 에 a 를 쓴다", diag.CodeRemovedForm},
		{"`C` 확신 150% 이상이면 `F` 한다", diag.CodeNumber},
		{"{} 로 `F` 한다", diag.CodeArgBlock},
		{"{a 1} 로 `F` 한다", diag.CodeArgBlock},
		{"`F` 해서 {a: 1} 에 쓴다", diag.CodeArgBlock},
		{"`F 한다", diag.CodeSyntax},
		{"`C` 진행한다", diag.CodeRemovedForm},
		{"`C` 판정한다", diag.CodeRemovedForm},
		{"`C` 면 `F` 로 되돌린다", diag.CodeRemovedForm},
		{"`F` 실행한다", diag.CodeUnknownStatement},
	}
	for _, c := range bad {
		_, err := bodyItemKo(scan.Item{Text: c.in, No: 1}, "업무", "t.md")
		if codeOfKo(err) != c.code {
			t.Errorf("%q: err = %v, want %s", c.in, err, c.code)
		}
	}
}
