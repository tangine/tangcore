//ff:func feature=custom type=test control=iteration dimension=1
//ff:what stubBody — 빈 본문, panic 하나, 0값 return 하나는 껍데기, 본문 없는 선언·다른 값·문장 둘 이상은 아니다
package custom

import (
	"go/ast"
	"testing"
)

func TestStubBody(t *testing.T) {
	src := "package p\n\n" +
		"func a() {}\n" +
		"func b() { panic(\"TODO\") }\n" +
		"func c() (float64, any) { return 0, nil }\n" +
		"func d() (string, bool, T) { return ``, false, T{} }\n" +
		"func e() (err error) { return }\n" +
		"func f() float64 { return 0.0 }\n" +
		"func g()\n" +
		"func h() (float64, any) { return 1, nil }\n" +
		"func i() error { x := 1; _ = x; return nil }\n" +
		"func j() string { return \"x\" }\n" +
		"func k() []int { return []int{1} }\n" +
		"func l() { println() }\n"
	f := mustGoFile(t, "p/a.go", src)
	want := map[string]bool{"a": true, "b": true, "c": true, "d": true, "e": true, "f": true}
	for _, decl := range f.ast.Decls {
		d := decl.(*ast.FuncDecl)
		if got := stubBody(d.Body); got != want[d.Name.Name] {
			t.Errorf("%s: stubBody = %v", d.Name.Name, got)
		}
	}
}
