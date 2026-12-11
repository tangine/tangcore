//ff:func feature=custom type=rule control=sequence
//ff:what pkgBuilder.firstIndexes — 길이 가드 없이 x[0]을 읽으면 TSV-018(가드는 같은 함수의 len(x)·range x·x == ""·맵이나 고정 배열 매개변수)
package custom

import (
	"fmt"
	"go/ast"
	"go/token"
)

// firstIndexes reports x[0] in the body of d when nothing in the same
// function shows x is not empty (TSV-018, the old PRV-14): x is a name or
// a selector chain (s.items), and the guards indexGuards finds are
// len(x) anywhere, range over x, a comparison of x with "" and a
// parameter x of map or fixed-size array type. Where the guard stands is
// not checked. Other indexes and other expressions indexed are not
// judged.
func (b *pkgBuilder) firstIndexes(f goFile, d *ast.FuncDecl) {
	guards := indexGuards(d)
	ast.Inspect(d.Body, func(n ast.Node) bool {
		ix, ok := n.(*ast.IndexExpr)
		if !ok {
			return true
		}
		lit, ok := ix.Index.(*ast.BasicLit)
		if key := exprKey(ix.X); ok && lit.Kind == token.INT && lit.Value == "0" && key != "" && !guards[key] {
			b.diags = append(b.diags, newDiagnostic(f.pos(ix.Pos()), CodeFirstIndex, fmt.Sprintf("%s of %s reads %s[0] without checking len(%s); guard it (if len(%s) == 0 { return ... }) — %s", d.Name.Name, b.pkg.Path, key, key, key, safetyFix)))
		}
		return true
	})
}
