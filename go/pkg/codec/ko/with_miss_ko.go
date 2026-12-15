//ff:func feature=tango type=parser control=selection
//ff:what withMissKo — the result of a 기준 clause that did not parse: backtrack, or an error once a {…} block was read
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// withMissKo is parseWithModifierKo's failure result. err (a malformed or
// second block) is returned as is. Otherwise a clause that already read a {…}
// rule argument block (hasBlock) is committed, so the miss is an error;
// without a block the miss backtracks: ok=false with s unconsumed.
func withMissKo(s string, hasBlock bool, err error, line int, path string) ([]string, []ast.DoArg, string, bool, error) {
	switch {
	case err != nil:
		return nil, nil, s, false, err
	case hasBlock:
		return nil, nil, s, false, errAtKo(path, line, diag.CodeArgBlock, "expected 그리고 `term` or 을 기준으로 하는 after the rule argument block, got %q", s)
	default:
		return nil, nil, s, false, nil
	}
}
