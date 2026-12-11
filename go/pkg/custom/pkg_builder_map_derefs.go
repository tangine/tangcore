//ff:func feature=custom type=rule control=sequence
//ff:what pkgBuilder.mapDerefs — 포인터 값 맵의 원소에서 바로 필드를 읽으면(m[k].Field) TSV-019: 없는 키면 nil이다
package custom

import (
	"fmt"
	"go/ast"
)

// mapDerefs reports m[k].F in the body of d when m is a map whose values
// are pointers (ptrMaps: declared so in the function or at the top of the
// file) and F is read, not called (TSV-019, the old PRV-15): a missing
// key gives nil and reading its field panics. A map of non-pointer values
// gives the zero value and is not reported; a slice or a map whose type
// is not written in reach (a struct field, another file) is not judged.
func (b *pkgBuilder) mapDerefs(f goFile, d *ast.FuncDecl) {
	maps := ptrMaps(f, d)
	if len(maps) == 0 {
		return
	}
	called := calledSels(d.Body)
	ast.Inspect(d.Body, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || called[sel] {
			return true
		}
		if ix, ok := sel.X.(*ast.IndexExpr); ok && maps[exprKey(ix.X)] {
			b.diags = append(b.diags, newDiagnostic(f.pos(sel.Pos()), CodeMapDeref, fmt.Sprintf("%s of %s reads .%s of an element of map %s, which is nil for a missing key; write v, ok := %s[k] and check ok and v != nil first — %s", d.Name.Name, b.pkg.Path, sel.Sel.Name, exprKey(ix.X), exprKey(ix.X), safetyFix)))
		}
		return true
	})
}
