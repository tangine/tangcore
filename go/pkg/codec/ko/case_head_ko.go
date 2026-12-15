//ff:func feature=tango type=parser control=sequence
//ff:what caseHeadKo — match a 사안 head '`X` 의 경우에' against caseHeadPatKo
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// caseHeadKo matches a 사안 head against caseHeadPatKo and returns the case
// with its name and line (the body is the caller's).
func caseHeadKo(it scan.Item, path string) (ast.Case, error) {
	toks, err := stmtToksKo(it, path)
	if err != nil {
		return ast.Case{}, err
	}
	pattern, final, form := caseHeadPatKo, "경우에", "`X` 의 경우에"
	if lastWordKo(toks) == "정하라" {
		pattern, final, form = abstractCasePatKo, "정하라", "`X` 의 경우를 정하라"
	}
	caps, ok := matchPatternKo(pattern, toks)
	if !ok {
		return ast.Case{}, formMissKo(toks, final, form, it.No, path)
	}
	c := ast.Case{Name: caps["name"][0].Parts[0], NameSpan: tokSpanKo(it, caps["name"][0])}
	c.Line, c.Col, c.EndLine, c.EndCol = stmtPosKo(it)
	return c, nil
}
