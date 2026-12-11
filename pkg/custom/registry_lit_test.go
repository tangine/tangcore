//ff:func feature=custom type=test control=iteration dimension=1
//ff:what registryLit — 파일의 toulmin 이름으로 쓴 Registry 복합 리터럴만, 초기값 없음·호출·다른 타입·다른 패키지는 아님
package custom

import (
	"go/ast"
	"testing"
)

func TestRegistryLit(t *testing.T) {
	q := qualifiers{toulmin: "tm"}
	if _, ok := registryLit(nil, q); ok {
		t.Error("nil initializer read")
	}
	cases := map[string]bool{
		"tm.Registry{}":               true,
		"tm.Registry{\"A\": {Fn: A}}": true,
		"toulmin.Registry{}":          false,
		"map[string]tm.FuncEntry{}":   false,
		"newFuncs()":                  false,
		"[]tm.Registry{}":             false,
	}
	for src, want := range cases {
		e := mustExpr(t, src)
		lit, ok := registryLit(e, q)
		if ok != want || ok && lit != e.(*ast.CompositeLit) {
			t.Errorf("%s: %v, want %v", src, ok, want)
		}
	}
}
