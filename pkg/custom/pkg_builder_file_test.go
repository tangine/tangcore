//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.file — 파일 경로·패키지 이름·import·최상위 선언(함수·구조체·Funcs 변수)을 모두 올린다(Funcs는 finish가 읽는다)
package custom

import "testing"

func TestPkgBuilderFile(t *testing.T) {
	b := newBuilder()
	b.file(mustGoFile(t, "p/a.go", "package p\n\nimport \"fmt\"\n\ntype T struct{ A int }\n\nfunc f() { fmt.Println() }\n\nfunc G() {}\n\nvar Funcs = 1\n"))
	p := b.pkg
	if len(p.Files) != 1 || p.Name != "p" || len(p.Imports) != 1 || len(p.Structs) != 1 || len(b.fnList) != 2 || b.funcs == nil || len(b.names) != 4 || len(b.diags) != 0 {
		t.Errorf("pkg = %+v names %v diags %v", p, b.names, b.diags)
	}
}
