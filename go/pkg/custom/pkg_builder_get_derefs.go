//ff:func feature=custom type=rule control=sequence
//ff:what pkgBuilder.getDerefs — Get*·Find* 메서드 결과에서 바로 필드를 읽으면(repo.GetUser().Name) TSV-020: 없으면 nil이다
package custom

import (
	"fmt"
	"go/ast"
)

// getDerefs reports x.GetY(...).F and x.FindY(...).F in body, a field
// read straight off the result of a Get or Find method (getterName),
// which is nil when nothing is found (TSV-020, the old PRV-16). A method
// called on the result (x.GetY().Z(), the nil-safe getter chains of
// generated code) and a function of an imported package (pkg.GetY().F)
// are not reported.
func (b *pkgBuilder) getDerefs(f goFile, body *ast.BlockStmt) {
	pkgs := importNames(f.ast)
	called := calledSels(body)
	ast.Inspect(body, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || called[sel] {
			return true
		}
		if name := getterName(sel.X, pkgs); name != "" {
			b.diags = append(b.diags, newDiagnostic(f.pos(sel.Pos()), CodeGetDeref, fmt.Sprintf("%s reads .%s straight off %s(), which may return nil; bind the result and check it (v := ...; if v == nil { return ... }) — %s", b.pkg.Path, sel.Sel.Name, name, safetyFix)))
		}
		return true
	})
}
