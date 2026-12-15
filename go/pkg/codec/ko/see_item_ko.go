//ff:func feature=tango type=parser control=sequence
//ff:what seeItemKo — match a 참조 statement '`p` 는 `path` 에서 참조한다' against seePatKo
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// seeItemKo matches a 참조 statement against seePatKo: the alias first, then
// the path before 에서 (`app/p` 에서 `p` 를 참조한다 matches nothing).
func seeItemKo(it scan.Item, path string) (ast.See, error) {
	toks, err := stmtToksKo(it, path)
	if err != nil {
		return ast.See{}, err
	}
	caps, ok := matchPatternKo(seePatKo, toks)
	if !ok {
		return ast.See{}, formMissKo(toks, "참조한다", "`p` 는 `path` 에서 참조한다", it.No, path)
	}
	if msg, bad := seePathProblemKo(caps["path"][0].Parts[0]); bad {
		return ast.See{}, errAtKo(path, it.No, diag.CodeSeePath, "%s", msg)
	}
	see := ast.See{Alias: caps["alias"][0].Parts[0], Package: caps["path"][0].Parts[0], AliasSpan: tokSpanKo(it, caps["alias"][0]), PackageSpan: tokSpanKo(it, caps["path"][0])}
	see.Line, see.Col, see.EndLine, see.EndCol = stmtPosKo(it)
	return see, nil
}
