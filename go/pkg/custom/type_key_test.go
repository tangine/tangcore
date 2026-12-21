//ff:func feature=custom type=test control=iteration dimension=1
//ff:what typeKey — 이름은 그대로, 빈 interface{}는 any, 메서드 있는 interface·포인터 등은 ?, 한정 타입은 selectorKey
package custom

import (
	"go/parser"
	"testing"
)

func TestTypeKey(t *testing.T) {
	q := qualifiers{tangine: "tangine"}
	cases := map[string]string{
		"bool":                        "bool",
		"interface{}":                 "any",
		"interface{ M() }":            "?",
		"*int":                        "?",
		"tangine.Context":             "tangine.Context",
		"other.Context":               "?",
		"[]tangine.Context":           "?",
		"func(tangine.Context) error": "?",
	}
	for src, want := range cases {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatal(err)
		}
		if got := typeKey(e, q); got != want {
			t.Errorf("typeKey(%s) = %q, want %q", src, got, want)
		}
	}
}
