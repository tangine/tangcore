//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestRenderNodeKo — renderNodeKo covers role words, using/(alias) checking, and 0~4 adnominal modifiers incl. 근거
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestRenderNodeKo checks the node variants in the adnominal canonical form: a bare
// general rule, a single-기준 counter rule using a function, a 기준+가중 except rule, a
// checking (판정) general rule, a 보고 (fail/review) level rule, the three-modifier
// composition (기준, 가중, 보고 joined by ", "), a bare-기준 general rule, rule
// argument blocks alone and after a term, and an unrenderable rule argument.
func TestRenderNodeKo(t *testing.T) {
	q08 := 0.8
	cases := []struct {
		n    ast.Node
		want string
	}{
		{ast.Node{Name: "인증", Role: ast.GeneralRule},
			"`인증` 은 일반 규칙이다"},
		{ast.Node{Name: "IP 차단", Role: ast.CounterRule, Using: &ast.Ref{Alias: "정책", Name: "IsIPBlocked"}, With: []string{"차단 목록"}},
			"`IP 차단` 은 `차단 목록` 을 기준으로 하는 `정책`.`IsIPBlocked` 쓰는 반박 규칙이다"},
		{ast.Node{Name: "저온", Role: ast.ExceptRule, Using: &ast.Ref{Alias: "센서", Name: "low"}, With: []string{"a", "b"}, Qualified: &q08},
			"`저온` 은 `a` 그리고 `b` 를 기준으로 하는, 가중치 0.8 의 `센서`.`low` 쓰는 예외 규칙이다"},
		{ast.Node{Name: "승인", Role: ast.GeneralRule, Checking: &ast.Ref{Name: "승인 가능"}},
			"`승인` 은 `승인 가능` 판정 쓰는 일반 규칙이다"},
		{ast.Node{Name: "원격 승인", Role: ast.GeneralRule, Checking: &ast.Ref{Alias: "대출", Name: "갱신 가능"}},
			"`원격 승인` 은 `대출`.`갱신 가능` 판정 쓰는 일반 규칙이다"},
		{ast.Node{Name: "소스", Role: ast.CounterRule, Using: &ast.Ref{Alias: "검사", Name: "F"}, Grounds: []string{"body"}, Qualified: &q08},
			"`소스` 는 `body` 를 근거로 하는, 가중치 0.8 의 `검사`.`F` 쓰는 반박 규칙이다"},
		{ast.Node{Name: "컵 없음", Role: ast.CounterRule, Using: &ast.Ref{Alias: "게이트", Name: "noCup"}, Level: ast.LevelFail},
			"`컵 없음` 은 실패를 보고하는 `게이트`.`noCup` 쓰는 반박 규칙이다"},
		{ast.Node{Name: "재고 부족", Role: ast.ExceptRule, Using: &ast.Ref{Alias: "게이트", Name: "lowStock"}, Level: ast.LevelReview},
			"`재고 부족` 은 검토를 보고하는 `게이트`.`lowStock` 쓰는 예외 규칙이다"},
		{ast.Node{Name: "IP 차단", Role: ast.CounterRule, Using: &ast.Ref{Alias: "정책", Name: "IsIPBlocked"}, With: []string{"차단 목록"}, Qualified: &q08, Level: ast.LevelFail},
			"`IP 차단` 은 `차단 목록` 을 기준으로 하는, 가중치 0.8 의, 실패를 보고하는 `정책`.`IsIPBlocked` 쓰는 반박 규칙이다"},
		{ast.Node{Name: "기본 승인", Role: ast.GeneralRule, With: []string{"승인 기준"}},
			"`기본 승인` 은 `승인 기준` 을 기준으로 하는 일반 규칙이다"},
		{ast.Node{Name: "비밀번호 맞음", Role: ast.GeneralRule, Using: &ast.Ref{Alias: "auth", Name: "VerifyPassword"}, Args: []ast.DoArg{{Name: "password", Kind: ast.CtxArg, Value: "request", Sub: "password"}}},
			"`비밀번호 맞음` 은 {password: 맥락[\"request\"][\"password\"]} 을 기준으로 하는 `auth`.`VerifyPassword` 쓰는 일반 규칙이다"},
		{ast.Node{Name: "IP 차단", Role: ast.CounterRule, Using: &ast.Ref{Alias: "정책", Name: "F"}, With: []string{"차단 목록"}, Args: []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "3"}}, Qualified: &q08},
			"`IP 차단` 은 `차단 목록` 그리고 {n: 3} 을 기준으로 하는, 가중치 0.8 의 `정책`.`F` 쓰는 반박 규칙이다"},
	}
	for _, c := range cases {
		if got, err := renderNodeKo(c.n); err != nil || got != c.want {
			t.Errorf("renderNodeKo(%+v) = %q, %v; want %q", c.n, got, err, c.want)
		}
	}
	if _, err := renderNodeKo(ast.Node{Name: "x", Args: []ast.DoArg{{Name: "a", Kind: ast.NumberArg, Value: "q"}}}); err == nil {
		t.Error("unrenderable rule argument: expected error")
	}
}
