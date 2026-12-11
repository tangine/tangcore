//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what pkgBuilder.unmarshals — 본문의 문장 목록(블록·case 절)마다 문장 하나씩 Unmarshal 오류를 버리는지 본다(TSV-017)
package custom

import "go/ast"

// unmarshals walks every statement list of body (blocks and the clauses
// of switch and select) and judges each statement with the statements
// after it in the same list (unmarshalStmt, TSV-017).
func (b *pkgBuilder) unmarshals(f goFile, body *ast.BlockStmt) {
	ast.Inspect(body, func(n ast.Node) bool {
		list := stmtList(n)
		for i, s := range list {
			b.unmarshalStmt(f, s, list[i+1:])
		}
		return true
	})
}
