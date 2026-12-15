//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseWithModifierKo — tentatively parse '`a` 그리고 {…} 을 기준으로 하는', backtracking on miss
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseWithModifierKo tentatively parses a leading 기준 adnominal modifier: terms
// (takeWithTermKo) — backtick Definitions terms and at most one {…} rule
// argument block, in any position — joined by 그리고, then '기준으로 하는'. It
// returns the terms (With) and the block's arguments (Args) in source order. ok
// is false — with s unconsumed — when the leading run is not followed by
// '기준으로 하는' (i.e. it is a '<fn> 쓰는' or '`Y` 판정 쓰는' clause instead), or when
// s does not start with a term at all; a '.' right after a backtick name
// short-circuits to false (a pkg.fn ref is never a Definitions term list).
// Malformed text also returns false so the caller's later '쓰는' check reports
// it — except once a {…} block was read: a clause with a block is committed, so
// a malformed rest is an error here (as are a malformed or second block).
func parseWithModifierKo(s string, line int, path string) ([]string, []ast.DoArg, string, bool, error) {
	var terms []string
	var args []ast.DoArg
	rest := s
	for {
		term, a, tail, ok, err := takeWithTermKo(rest, args != nil, line, path)
		if err != nil || !ok {
			return withMissKo(s, args != nil, err, line, path)
		}
		if a != nil {
			args = a
		} else {
			terms = append(terms, term)
		}
		rest = skipParticlesKo(tail)
		r, more := takeKeywordKo(rest, "그리고")
		if !more {
			break
		}
		rest = r
	}
	if r, ok := takeKeywordKo(rest, "기준으로"); ok {
		if r2, ok2 := takeKeywordKo(r, "하는"); ok2 {
			return terms, args, r2, true, nil
		}
	}
	return withMissKo(s, args != nil, nil, line, path)
}
