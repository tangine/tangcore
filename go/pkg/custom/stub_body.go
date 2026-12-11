//ff:func feature=custom type=util control=selection
//ff:what stubBody — 함수 본문이 비었거나, panic 하나이거나, 0값만 돌려주는 return 하나뿐인지(TSV-014). 본문 없는 선언은 아니다
package custom

import "go/ast"

// stubBody reports whether body is a stub, the old yongol XFF-40 shapes:
// empty, a single panic call (panic("TODO")), or a single return of zero
// values only (return nil, return 0, nil). A declaration without a body
// (implemented elsewhere) is not a stub.
func stubBody(body *ast.BlockStmt) bool {
	switch {
	case body == nil:
		return false
	case len(body.List) == 0:
		return true
	case len(body.List) == 1:
		return stubStmt(body.List[0])
	}
	return false
}
