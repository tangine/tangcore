//ff:func feature=custom type=rule control=sequence
//ff:what pkgBuilder.panics — 함수 본문의 panic 호출마다 TSV-015. 본문이 panic 하나뿐인 rule·do 함수는 TSV-014가 이미 알려 건너뛴다
package custom

import (
	"fmt"
	"go/ast"
)

// panics reports every panic call in the body of d (TSV-015): a panic in
// a custom function stops the process that TANGDOWN runs in, where an error
// would fail only the one call. A rule or do function whose whole body is
// a lone panic is a stub, reported by funcDecl (TSV-014), and is skipped
// here so one fault gives one code.
func (b *pkgBuilder) panics(f goFile, d *ast.FuncDecl, q qualifiers) {
	if kind, _ := hostShape(d, q); d.Recv == nil && kind != "" && stubBody(d.Body) {
		return
	}
	ast.Inspect(d.Body, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && isPanicCall(e) {
			b.diags = append(b.diags, newDiagnostic(f.pos(e.Pos()), CodePanic, fmt.Sprintf("%s of %s calls panic; %s", d.Name.Name, b.pkg.Path, safetyFix)))
		}
		return true
	})
}
