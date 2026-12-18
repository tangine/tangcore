//ff:func feature=tango type=parser control=selection
//ff:what RenderStmt — regenerate one AST element as its English canonical statement text (doc.Codec)
package en

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"strconv"
)

// Compile-time assertion that ENCodec fully satisfies the doc.Codec contract
// (Locale + Encode from earlier phases, RenderStmt completed here).
var _ doc.Codec = (*ENCodec)(nil)

// RenderStmt resolves ref to its AST element via doc.ResolveStmt and regenerates
// the English canonical statement text (README contract §3). The result is a
// single line except for a Rules inline rule, whose nested condition tree renders
// multi-line; the core renderer owns list markers and section indentation. The
// Subject resolves to a doc.Subject; a bare string is a legacy Line-less run/check
// case name (only from a decoded stream), disambiguated by the slotKind at Path[1]
// (ResolveStmt yields such a string only for a 3-element Path). ResolveStmt
// returns a closed set of element types; the one left after the cases below is
// ast.Internal, so the default case renders it.
func (ENCodec) RenderStmt(d *doc.Doc, ref doc.StmtRef) (string, error) {
	el, err := doc.ResolveStmt(d, ref)
	if err != nil {
		return "", err
	}
	switch v := el.(type) {
	case doc.Subject:
		return renderSubject(v), nil
	case string:
		return renderRunCheck(ref.Path[1], v)
	case ast.See:
		return renderSee(v), nil
	case ast.Definition:
		return renderDefinition(v), nil
	case ast.Field:
		return renderField(v), nil
	case ast.InlineRule:
		return renderRule(v)
	case ast.DoArg:
		prefix := "Alpha is "
		if ref.Path[1] == 7 {
			prefix = "Exponent is "
		}
		text, err := renderCtxRef(v.Value, v.Sub)
		if err != nil {
			return "", err
		}
		return prefix + text + ".", nil
	case float64:
		pct := strconv.FormatFloat(v*100, 'f', 0, 64) + "%"
		switch ref.Path[1] {
		case 9:
			return "Weaken by " + pct + " per tick.", nil
		case 10:
			return "Recover by " + pct + " per tick.", nil
		case 11:
			return "Strengthen by " + pct + " per tick.", nil
		case 12:
			return "Minimum " + pct + ".", nil
		case 13:
			return "Maximum " + pct + ".", nil
		}
		prefix := "Alpha is "
		if ref.Path[1] == 7 {
			prefix = "Exponent is "
		}
		return prefix + strconv.FormatFloat(v, 'f', -1, 64) + ".", nil
	case ast.Span:
		return "Cycles are allowed.", nil
	case ast.Case:
		if len(ref.Path) == 2 {
			return "define the case of `" + v.Name + "`", nil
		}
		return renderCase(v), nil
	case ast.Require:
		return renderRequire(v), nil
	case ast.Node:
		return renderNode(v)
	case ast.Attack:
		return renderAttack(v), nil
	case ast.Supersede:
		return renderSupersede(v), nil
	case ast.Exec:
		return renderExec(v)
	case ast.Endpoint:
		return renderEndpoint(v), nil
	default:
		return renderInternal(el.(ast.Internal))
	}
}
