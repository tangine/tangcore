//ff:func feature=tango type=analyzer control=iteration dimension=1
//ff:what TestSignatureKind — rule, do and invalid signatures, qualified and unqualified
package gen

import (
	goast "go/ast"
	"go/parser"
	"testing"
)

func TestSignatureKind(t *testing.T) {
	cases := map[string]funcKind{
		`func(toulmin.Context, toulmin.Backing) error`:                       funcKindDo,
		`func(c Context, s Specs) (v float64, r any)`:                        funcKindInvalid,
		`func(c Context, s Backing) (v float64, r any)`:                      funcKindRule,
		`func(toulmin.Context, toulmin.Backing) (bool, interface{})`:         funcKindRule,
		`func(toulmin.Context, toulmin.Backing) (string, error)`:             funcKindInvalid,
		`func(toulmin.Context, toulmin.Backing) (float64, interface{ M() })`: funcKindInvalid,
		`func(toulmin.Context, toulmin.Backing)`:                             funcKindInvalid,
		`func(toulmin.Context) error`:                                        funcKindInvalid,
		`func(a, b int) error`:                                               funcKindInvalid,
		`func(c toulmin.Context, s toulmin.Other) error`:                     funcKindInvalid,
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
