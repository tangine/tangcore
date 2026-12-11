//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.safety — custom 파일의 함수·메서드 본문에 런타임 안전 규칙을 돌리고, init·yongl import 생성 파일·std 모듈은 건너뛴다
package custom

import (
	"slices"
	"testing"
)

func TestPkgBuilderSafety(t *testing.T) {
	src := "package p\n\n" +
		"func init() { panic(\"setup\") }\n" + // 3: init is skipped
		"type T struct{}\n" +
		"func (T) M(xs []int) int { return xs[0] }\n" + // 5: methods too
		"func F(b []byte) { json.Unmarshal(b, nil) }\n" // 6
	b, _ := builderOf(t, "")
	b.safety(mustGoFile(t, "p/a.go", src))
	want := []string{"p/a.go:5:35 " + CodeFirstIndex, "p/a.go:6:20 " + CodeUnmarshal}
	if got := diagCodes("", b.diags); !slices.Equal(got, want) {
		t.Errorf("diags = %v\nwant %v", got, want)
	}
	g := newBuilder()
	g.safety(mustGoFile(t, "p/client.go", generatedMarker+"\n\npackage p\n\nfunc F() { panic(\"x\") }\n"))
	if len(g.diags) != 0 {
		t.Errorf("generated client: %v", diagCodes("", g.diags))
	}
	s := newBuilder()
	s.std = true
	s.file(mustGoFile(t, "p/a.go", "package p\n\nfunc F() { panic(\"x\") }\n"))
	if len(s.diags) != 0 {
		t.Errorf("std: %v", diagCodes("", s.diags))
	}
}
