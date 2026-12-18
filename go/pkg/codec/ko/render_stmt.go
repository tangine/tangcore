//ff:func feature=tango type=parser control=selection
//ff:what RenderStmt — regenerate one AST element as its Korean canonical statement text (doc.Codec)
package ko

import (
	"github.com/geul-org/gogeul/pkg/toulmin"
	"strconv"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// Compile-time assertion that KoCodec fully satisfies the doc.Codec contract
// (Locale + Encode from earlier phases, RenderStmt completed here).
var _ doc.Codec = (*KoCodec)(nil)

// RenderStmt resolves ref to its AST element via doc.ResolveStmt and regenerates the
// Korean canonical statement text (README contract §3). The result is a single line
// except for a Rules inline rule, whose nested condition tree renders multi-line; the
// core renderer owns list markers and section indentation. The Subject (Sec 주제)
// renders from the package and document name (doc.Subject, read off d.AST so it
// does not depend on the element type ResolveStmt yields for it). A bare string is
// a Line-less run/check case name, rendered by the slotKind at Path[1]
// (ResolveStmt yields a run/check name only for a 3-step [i, slotKind, j] path). ResolveStmt yields no element type besides those listed,
// so the remaining one is ast.Internal (the EN codec's RenderStmt does the same).
func (KoCodec) RenderStmt(d *doc.Doc, ref doc.StmtRef) (string, error) {
	el, err := doc.ResolveStmt(d, ref)
	if err != nil {
		return "", err
	}
	if ref.Sec == toulmin.SectionSubject {
		return renderSubjectKo(doc.Subject{Package: d.AST.Package, Name: d.AST.Subject}), nil
	}
	switch v := el.(type) {
	case string:
		return renderRunCheckKo(ref.Path[1], v)
	case ast.See:
		return renderSeeKo(v), nil
	case ast.Definition:
		return renderDefinitionKo(v), nil
	case ast.Field:
		return renderFieldKo(v), nil
	case ast.InlineRule:
		return renderInlineRuleKo(v)
	case ast.DoArg:
		prefix := "알파는 "
		if ref.Path[1] == 7 {
			prefix = "지수는 "
		}
		text, err := renderCtxRefKo(v.Value, v.Sub)
		if err != nil {
			return "", err
		}
		return prefix + text + " 이다.", nil
	case float64:
		pct := strconv.FormatFloat(v*100, 'f', 0, 64) + "%"
		switch ref.Path[1] {
		case 8:
			return "이전판정을 " + pct + " 유지한다.", nil
		case 9:
			return "틱을 반복할수록 " + pct + " 약화한다.", nil
		case 11:
			return "틱을 반복할수록 " + pct + " 강화한다.", nil
		case 12:
			return "최소 " + pct + "까지", nil
		case 13:
			return "최대 " + pct + "까지", nil
		case 10:
			return "틱을 반복할수록 " + pct + " 회복한다.", nil
		}
		prefix := "알파는 "
		if ref.Path[1] == 7 {
			prefix = "지수는 "
		}
		return prefix + strconv.FormatFloat(v, 'f', -1, 64) + "이다.", nil
	case ast.Span:
		return "순환 가능하다.", nil
	case ast.Case:
		if len(ref.Path) == 2 {
			return "`" + v.Name + "` 의 경우를 정하라", nil
		}
		return renderCaseKo(v), nil
	case ast.Require:
		return renderRequireKo(v), nil
	case ast.Node:
		return renderNodeKo(v)
	case ast.Attack:
		return renderAttackKo(v), nil
	case ast.Supersede:
		return renderSupersedeKo(v), nil
	case ast.Exec:
		return renderExecKo(v)
	case ast.Endpoint:
		return renderEndpointKo(v), nil
	default:
		return renderInternalKo(el.(ast.Internal))
	}
}
