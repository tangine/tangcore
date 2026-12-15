//ff:func feature=tango type=parser control=sequence
//ff:what TestRenderInlineRuleKoHost — a host rule renders '… 쓰는 규칙이다' with optional 기준/근거 modifiers and a {…} rule argument block, re-parses, and rejects an unrenderable argument
package ko

import (
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestRenderInlineRuleKoHost(t *testing.T) {
	bare := ast.InlineRule{Name: "시도 소진", Using: &ast.Ref{Alias: "래칫", Name: "triesExhausted"}}
	got, err := renderInlineRuleKo(bare)
	if err != nil || got != "`시도 소진` 은 `래칫`.`triesExhausted` 쓰는 규칙이다" {
		t.Fatalf("bare = %q, %v", got, err)
	}
	full := ast.InlineRule{Name: "시도 소진", Using: &ast.Ref{Alias: "래칫", Name: "triesExhausted"}, With: []string{"최대 시도"}, Grounds: []string{"시도 기록"}, Line: 3}
	got, err = renderInlineRuleKo(full)
	if err != nil || got != "`시도 소진` 은 `최대 시도` 를 기준으로 하는 `시도 기록` 을 근거로 하는 `래칫`.`triesExhausted` 쓰는 규칙이다" {
		t.Fatalf("full = %q, %v", got, err)
	}
	back, err := ruleItemKo(scan.Item{Text: got, No: 3}, "t.md")
	zeroPosKo(&back)
	if err != nil || !reflect.DeepEqual(back, full) {
		t.Fatalf("round trip = %+v, %v", back, err)
	}
	withArgs := ast.InlineRule{Name: "차단", Using: &ast.Ref{Alias: "정책", Name: "Blocked"}, With: []string{"차단 목록"}, Args: []ast.DoArg{{Name: "ip", Kind: ast.CtxArg, Value: "request", Sub: "ip"}, {Name: "ports", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.NumberArg, Value: "80"}}}}, Line: 4}
	got, err = renderInlineRuleKo(withArgs)
	if err != nil || got != "`차단` 은 `차단 목록` 그리고 {ip: 맥락[\"request\"][\"ip\"], ports: [80]} 을 기준으로 하는 `정책`.`Blocked` 쓰는 규칙이다" {
		t.Fatalf("withArgs = %q, %v", got, err)
	}
	back, err = ruleItemKo(scan.Item{Text: got, No: 4}, "t.md")
	zeroPosKo(&back)
	if err != nil || !reflect.DeepEqual(back, withArgs) {
		t.Fatalf("args round trip = %+v, %v", back, err)
	}
	if _, err := renderInlineRuleKo(ast.InlineRule{Name: "x", Using: &ast.Ref{Name: "f"}, Args: []ast.DoArg{{Name: "a", Kind: ast.ArrayArg, Items: []ast.DoArg{{Name: "named", Kind: ast.NumberArg, Value: "1"}}}}}); err == nil {
		t.Fatal("unrenderable rule argument: expected error")
	}
}
