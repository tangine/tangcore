//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestCaseItemKo — 사안 body forms parse by pattern; S3 misreads and malformed clauses are coded errors
package ko

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestCaseItemKo(t *testing.T) {
	ok := []struct {
		in   string
		slot int
		want string
	}{
		{"`f` 는 필수다", 0, `"requires":[{"field":"f","line":1}]`},
		{"`f` 필수다, 타입 `a`.`T`", 0, `"type":"a.T"`},
		{"`f` 는 필수다 타입 Currency", 0, `"type":"Currency"`},
		{"`X` 는 일반 규칙이다", 1, `"role":0`},
		{"`X` 는 `a` 그리고 {k: 맥락[\"u\"][\"k\"], items: [{a: 맥락[\"x\"]}, 맥락[\"y\"][\"z\"]]} 를 기준으로 하는, `g` 그리고 `h` 를 근거로 하는, 가중치 0.8의, 실패를 보고하는 `p`.`f` 쓰는 반박 규칙이다", 1,
			`"using":{"alias":"p","name":"f"},"with":["a"],"args":[{"name":"k","kind":"ctx","value":"u","sub":"k"},{"name":"items","kind":"array","value":"","items":[{"name":"","kind":"object","value":"","items":[{"name":"a","kind":"ctx","value":"x"}]},{"name":"","kind":"ctx","value":"y","sub":"z"}]}],"qualified":0.8,"grounds":["g","h"],"level":1`},
		{"`X` 는 검토 를 보고하는 `Y` 판정 쓰는 예외 규칙이다", 1, `"checking":{"name":"Y"}`},
		{"`Y` 이면 `X` 무효다", 2, `"attacker":"Y"`},
		{"`Y` 면 `X` 를 0.5의 세기로 공격한다", 2, `"force":0.5`},
		{"`X` 면 `Y` 배제한다", 4, `"superseder":"X","superseded":"Y"`},
		{"`A` > `B` > `C` 순서로 배제한다", 4, `"chain":["A","B","C"]`},
	}
	for _, c := range ok {
		var cs ast.Case
		slot, err := caseItemKo(&cs, scan.Item{Text: c.in, No: 1}, "t.md")
		zeroPosKo(&cs)
		js, _ := json.Marshal(cs)
		if err != nil || slot != c.slot || !strings.Contains(string(js), c.want) {
			t.Errorf("%q: slot %d %s err=%v, want %d %s", c.in, slot, js, err, c.slot, c.want)
		}
	}
	bad := []struct{ in, code string }{
		{"`y` 와 `x` 무효다", diag.CodeSyntax},
		{"`y` `x` 무효다", diag.CodeSyntax},
		{"`y` 와 `x` 를 0.5의 세기로 공격한다", diag.CodeSyntax},
		{"`y` 면 `x` 를 1.5의 세기로 공격한다", diag.CodeNumber},
		{"`y` 면 `x` 를 1e-1의 세기로 공격한다", diag.CodeNumber},
		{"`x` 와 `y` 배제한다", diag.CodeSyntax},
		{"`A` > `B` 순서로 배제한다", diag.CodeSupersedeChain},
		{"`A` > `B` > `A` 순서로 배제한다", diag.CodeSupersedeChain},
		{"`A` `B` `C` 순서로 배제한다", diag.CodeSyntax},
		{"`f` 는 필수다 extra", diag.CodeSyntax},
		{"`X` 는 그냥 일반 규칙이다", diag.CodeSyntax},
		{"`X` 는 {a: 1} 그리고 {b: 1} 을 기준으로 하는 일반 규칙이다", diag.CodeArgBlock},
		{"`X` 는 {} 을 기준으로 하는 일반 규칙이다", diag.CodeArgBlock},
		{"`X` 는 {a} 을 기준으로 하는 일반 규칙이다", diag.CodeArgBlock},
		{"`X` 는 가중치 2 의 일반 규칙이다", diag.CodeNumber},
		{"`C` 면 `F` 한다", diag.CodeRemovedForm},
		{"`C` 진행한다", diag.CodeRemovedForm},
		{"아무 말", diag.CodeUnknownStatement},
		{"`X 무효다", diag.CodeSyntax},
	}
	for _, c := range bad {
		var cs ast.Case
		if _, err := caseItemKo(&cs, scan.Item{Text: c.in, No: 1}, "t.md"); codeOfKo(err) != c.code {
			t.Errorf("%q: err = %v, want %s", c.in, err, c.code)
		}
	}
	if _, ok, _ := requireItemKo(scan.Item{Text: "`f 는 필수다"}, "t.md"); ok {
		t.Error("requireItemKo took an untokenizable item")
	}
}
