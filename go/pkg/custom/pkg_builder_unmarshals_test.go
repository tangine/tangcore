//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.unmarshals — Unmarshal 식 문장, 받고 읽지 않은 오류(case 절 안도)는 TSV-017, 검사·return·_·필드에 받기·다른 패키지는 진단 없음
package custom

import (
	"go/ast"
	"slices"
	"testing"
)

func TestPkgBuilderUnmarshals(t *testing.T) {
	src := "package p\n\n" +
		"func a(b []byte) { var v T; json.Unmarshal(b, &v) }\n" + // 3
		"func c(b []byte) { var v T; err := yaml.Unmarshal(b, &v); _ = v }\n" + // 4
		"func d(b []byte, k int) { switch k { case 1: xml.Unmarshal(b, nil) } }\n" + // 5
		"func e(b []byte) { if err := toml.Unmarshal(b, nil); true { } }\n" + // 6
		"func f(b []byte) error { if err := json.Unmarshal(b, nil); err != nil { return err }; return nil }\n" +
		"func g(b []byte) error { err := json.Unmarshal(b, nil); return err }\n" +
		"func h(b []byte) error { return json.Unmarshal(b, nil) }\n" +
		"func i(b []byte) { _ = json.Unmarshal(b, nil) }\n" +
		"func j(b []byte, s *S) { s.err = json.Unmarshal(b, nil) }\n" +
		"func k(b []byte) { proto.Unmarshal(b, nil) }\n"
	got := eachFunc(t, src, func(b *pkgBuilder, f goFile, d *ast.FuncDecl) { b.unmarshals(f, d.Body) })
	want := []string{
		"p/a.go:3:29 " + CodeUnmarshal,
		"p/a.go:4:36 " + CodeUnmarshal,
		"p/a.go:5:46 " + CodeUnmarshal,
		"p/a.go:6:30 " + CodeUnmarshal,
	}
	if !slices.Equal(got, want) {
		t.Errorf("diags = %v\nwant %v", got, want)
	}
}
