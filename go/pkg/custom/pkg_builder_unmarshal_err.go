//ff:func feature=custom type=rule control=sequence
//ff:what pkgBuilder.unmarshalErr — err := json.Unmarshal(...)처럼 오류를 변수 하나에 받고 그 변수를 뒤에서 읽지 않으면 TSV-017(_에 받으면 일부러 버린 것으로 본다)
package custom

import (
	"fmt"
	"go/ast"
)

// unmarshalErr reports a assigning the error of an Unmarshal call to a
// variable that none of after reads (TSV-017). Assigning it to _ is a
// written decision to drop it, as in the old PRV-12, and a field or index
// on the left keeps the error: neither is reported.
func (b *pkgBuilder) unmarshalErr(f goFile, a *ast.AssignStmt, after []ast.Node) {
	if len(a.Lhs) != 1 || len(a.Rhs) != 1 || !isUnmarshalCall(a.Rhs[0]) {
		return
	}
	id, ok := a.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" || usesName(after, id.Name) {
		return
	}
	b.diags = append(b.diags, newDiagnostic(f.pos(a.Rhs[0].Pos()), CodeUnmarshal, fmt.Sprintf("%s assigns the error of Unmarshal to %s but never checks it; check it and return it", b.pkg.Path, id.Name)))
}
