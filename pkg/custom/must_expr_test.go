//ff:func feature=custom type=test-helper control=sequence
//ff:what mustExpr — 시험용: Go 식 원문을 파싱한다(문법 오류면 시험 실패)
package custom

import (
	"go/ast"
	"go/parser"
	"testing"
)

// mustExpr parses the Go expression src.
func mustExpr(t *testing.T, src string) ast.Expr {
	t.Helper()
	e, err := parser.ParseExpr(src)
	if err != nil {
		t.Fatalf("parse %s: %v", src, err)
	}
	return e
}
