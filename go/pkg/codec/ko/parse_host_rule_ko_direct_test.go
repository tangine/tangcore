//ff:func feature=tango type=parser control=sequence
//ff:what TestParseHostRuleKoDirect — a full host declaration yields name, host ref, criteria, rule arguments and grounds
package ko

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestParseHostRuleKoDirect(t *testing.T) {
	rule, ok, err := parseHostRuleKo(scan.Item{Text: "`시도 소진` 은 `최대 시도` 를 기준으로 하는 `시도 기록` 그리고 `로그` 를 근거로 하는 `래칫`.`triesExhausted` 쓰는 규칙이다", No: 7}, "t.md")
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	want := ast.InlineRule{Name: "시도 소진", Using: &ast.Ref{Alias: "래칫", Name: "triesExhausted"}, With: []string{"최대 시도"}, Grounds: []string{"시도 기록", "로그"}, Line: 7}
	zeroPosKo(&rule)
	if !reflect.DeepEqual(rule, want) {
		t.Fatalf("rule = %+v, want %+v", rule, want)
	}
	args, ok, err := parseHostRuleKo(scan.Item{Text: "`비밀번호 맞음` 은 {password-hash: 맥락[\"user\"][\"password-hash\"], password: 맥락[\"request\"][\"password\"]} 을 기준으로 하는 `auth`.`VerifyPassword` 쓰는 규칙이다", No: 9}, "t.md")
	wantArgs := ast.InlineRule{Name: "비밀번호 맞음", Using: &ast.Ref{Alias: "auth", Name: "VerifyPassword"}, Args: []ast.DoArg{{Name: "password-hash", Kind: ast.CtxArg, Value: "user", Sub: "password-hash"}, {Name: "password", Kind: ast.CtxArg, Value: "request", Sub: "password"}}, Line: 9}
	zeroPosKo(&args)
	if err != nil || !ok || !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args = %+v ok=%v err=%v", args, ok, err)
	}
	bare, ok, err := parseHostRuleKo(scan.Item{Text: "`단순` 은 `검사` 쓰는 규칙이다", No: 8}, "t.md")
	if err != nil || !ok || bare.Using == nil || bare.Using.Name != "검사" || bare.Using.Alias != "" || bare.Grounds != nil || bare.With != nil {
		t.Fatalf("bare = %+v ok=%v err=%v", bare, ok, err)
	}
}
