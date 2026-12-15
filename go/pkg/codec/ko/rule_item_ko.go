//ff:func feature=tango type=parser control=selection
//ff:what ruleItemKo — parse one 규칙 entry: a host declaration; the removed condition rule ('<조건> `n` 이다') is TGP-020
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// ruleItemKo parses a 규칙 entry. An entry ending in 규칙이다 is a host
// declaration (hostRuleItemKo). An entry ending in 이다 is the removed
// condition rule form ('<조건> `n` 이다', '다음이면 `n` 이다') and is rejected
// with TGP-020: an atomic judgment is a rule function. Anything else is no
// 규칙 statement (TGP-013).
func ruleItemKo(it scan.Item, path string) (ast.InlineRule, error) {
	if rule, ok, err := hostRuleItemKo(it, path); ok || err != nil {
		return rule, err
	}
	toks, err := blockToksKo(it, path)
	switch {
	case err != nil:
	case lastWordKo(toks) == "이다":
		err = errAtKo(path, it.No, diag.CodeRemovedForm, "the condition rule form '<조건> `이름` 이다' was removed; declare a host rule: '`이름` 은 {…} 을 기준으로 하는 `expression`.`F` 쓰는 규칙이다'")
	default:
		err = formMissKo(toks, "규칙이다", "`이름` 은 … `별칭`.`함수` 쓰는 규칙이다", it.No, path)
	}
	return ast.InlineRule{}, err
}
