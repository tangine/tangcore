//ff:func feature=custom type=test control=sequence
//ff:what parseFiles — 파싱된 파일만 돌려주고 못 읽는 파일은 TSP-001, 문법 오류 파일은 TSP-002로 빠진다
package custom

import (
	"go/token"
	"path/filepath"
	"slices"
	"testing"
)

func TestParseFiles(t *testing.T) {
	dir := writeTree(t, map[string]string{"a.go": "package a\n", "b.go": "package b\n\nimport 5\n"})
	paths := []string{filepath.Join(dir, "a.go"), filepath.Join(dir, "b.go"), filepath.Join(dir, "none.go")}
	files, diags := parseFiles(token.NewFileSet(), paths)
	if len(files) != 1 || files[0].path != paths[0] || string(files[0].src) != "package a\n" || files[0].ast.Name.Name != "a" {
		t.Errorf("files = %+v", files)
	}
	want := []string{"b.go:3:8 " + CodeSyntax, "none.go:0:0 " + CodeRead}
	if got := diagCodes(dir, diags); !slices.Equal(got, want) {
		t.Errorf("diags = %v, want %v", got, want)
	}
}
