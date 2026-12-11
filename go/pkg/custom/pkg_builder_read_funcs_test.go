//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.readFuncs — Funcs 없음은 참, 리터럴 아님은 TSV-007과 거짓, 항목마다 읽어 키를 하나라도 모르면 거짓
package custom

import (
	"slices"
	"testing"
)

func TestPkgBuilderReadFuncs(t *testing.T) {
	if b := newBuilder(); !b.readFuncs() || b.diags != nil {
		t.Errorf("no Funcs: %v", b.diags)
	}
	b, _ := builderOf(t, "var Funcs = make(tm.Registry)\n")
	if b.readFuncs() || !slices.Equal(diagCodes("", b.diags), []string{"p/a.go:5:5 " + CodeFuncsLiteral}) {
		t.Errorf("call: %v", b.diags)
	}
	c, _ := builderOf(t, "var Funcs = tm.Registry{\"A\": {}, name: {}}\n")
	if c.readFuncs() || len(c.pkg.Funcs) != 1 || len(c.diags) != 2 {
		t.Errorf("const key: %+v %v", c.pkg.Funcs, c.diags)
	}
	d, _ := builderOf(t, "var Funcs = tm.Registry{\"A\": {}, \"B\": 1}\n")
	if !d.readFuncs() || len(d.pkg.Funcs) != 2 || d.pkg.Funcs[1].Name != "B" {
		t.Errorf("string keys: %+v %v", d.pkg.Funcs, d.diags)
	}
}
