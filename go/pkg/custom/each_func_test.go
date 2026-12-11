//ff:func feature=custom type=test-helper control=iteration dimension=1
//ff:what eachFunc — 시험용: 원문을 p/a.go로 파싱해 함수 선언마다 fn을 부르고, 쌓인 진단을 "경로:줄:열 코드"로 돌려준다
package custom

import (
	"go/ast"
	"testing"
)

// eachFunc parses src as p/a.go, calls fn with a new builder, the file
// and every function declaration of it, and returns the findings as
// diagCodes gives them.
func eachFunc(t *testing.T, src string, fn func(*pkgBuilder, goFile, *ast.FuncDecl)) []string {
	t.Helper()
	f := mustGoFile(t, "p/a.go", src)
	b := newBuilder()
	for _, d := range f.ast.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			fn(b, f, fd)
		}
	}
	return diagCodes("", b.diags)
}
