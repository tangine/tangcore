//ff:func feature=custom type=test control=sequence
//ff:what parseGoFile — 바른 파일은 AST, 문법 오류 파일은 AST 없이 오류를 열 개 넘게도 모두 TSP-002로
package custom

import (
	"go/token"
	"strings"
	"testing"
)

func TestParseGoFile(t *testing.T) {
	fset := token.NewFileSet()
	f, diags := parseGoFile(fset, "p/a.go", []byte("package p\n"))
	if f == nil || f.Name.Name != "p" || diags != nil {
		t.Errorf("ok file: %v %v", f, diags)
	}
	// Twelve bad declarations: AllErrors reports past the first ten.
	bad := "package p\n" + strings.Repeat("func (\n}\n", 12)
	f, diags = parseGoFile(fset, "p/b.go", []byte(bad))
	if f != nil || len(diags) <= 10 || diags[0].Code != CodeSyntax || diags[0].File != "p/b.go" {
		t.Errorf("bad file: %v, %d diags %v", f, len(diags), diags)
	}
}
