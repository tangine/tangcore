//ff:func feature=custom type=rule control=selection
//ff:what pkgBuilder.unmarshalStmt — 문장 하나: Unmarshal을 식 문장으로 부르면 TSV-017, 오류를 변수에 받으면 뒤에서 쓰는지 unmarshalErr로 본다(if 머리의 대입은 조건·본문에서)
package custom

import (
	"fmt"
	"go/ast"
)

// unmarshalStmt judges statement s, rest being the statements after it in
// its list (TSV-017): an Unmarshal called as a statement drops its error;
// an Unmarshal whose error is assigned must have that variable read
// afterwards (unmarshalErr), in rest, or in the condition, body or else
// of an if whose init it is. A return of the call passes the error on.
func (b *pkgBuilder) unmarshalStmt(f goFile, s ast.Stmt, rest []ast.Stmt) {
	switch s := s.(type) {
	case *ast.ExprStmt:
		if isUnmarshalCall(s.X) {
			b.diags = append(b.diags, newDiagnostic(f.pos(s.X.Pos()), CodeUnmarshal, fmt.Sprintf("%s drops the error of Unmarshal; check it and return it (if err := ...; err != nil { return ... })", b.pkg.Path)))
		}
	case *ast.AssignStmt:
		b.unmarshalErr(f, s, stmtNodes(rest))
	case *ast.IfStmt:
		if a, ok := s.Init.(*ast.AssignStmt); ok {
			b.unmarshalErr(f, a, []ast.Node{s.Cond, s.Body, s.Else})
		}
	}
}
