//ff:func feature=tangdown type=analyzer control=iteration dimension=1
//ff:what TestSignatureKind — rule, do and invalid signatures, qualified and unqualified
package gen

import (
	goast "go/ast"
	"go/parser"
	"testing"
)

func TestSignatureKind(t *testing.T) {
	cases := map[string]funcKind{
		`func(tangine.Context, tangine.Backing) error`:                       funcKindDo,
		`func(c Context, s Specs) (v float64, r any)`:                        funcKindInvalid,
		`func(c Context, s Backing) (v float64, r any)`:                      funcKindRule,
		`func(tangine.Context, tangine.Backing) (bool, interface{})`:         funcKindRule,
		`func(tangine.Context, tangine.Backing) (string, error)`:             funcKindInvalid,
		`func(tangine.Context, tangine.Backing) (float64, interface{ M() })`: funcKindInvalid,
		`func(tangine.Context, tangine.Backing)`:                             funcKindInvalid,
		`func(tangine.Context) error`:                                        funcKindInvalid,
		`func(a, b int) error`:                                               funcKindInvalid,
		`func(c tangine.Context, s tangine.Other) error`:                     funcKindInvalid,
	}
	for src, want := range cases {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got := signatureKind(e.(*goast.FuncType)); got != want {
			t.Errorf("%s: got %v, want %v", src, got, want)
		}
	}
}
