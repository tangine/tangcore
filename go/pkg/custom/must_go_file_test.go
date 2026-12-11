//ff:func feature=custom type=test-helper control=sequence
//ff:what mustGoFile — 시험용: Go 원문 문자열을 파싱해 goFile로(문법 오류면 시험 실패)
package custom

import (
	"go/parser"
	"go/token"
	"testing"
)

// mustGoFile parses src as the file path and returns it as a goFile.
func mustGoFile(t *testing.T, path, src string) goFile {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return goFile{path: path, src: []byte(src), ast: f, fset: fset}
}
