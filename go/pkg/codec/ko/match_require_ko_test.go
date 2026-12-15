//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestMatchRequireKo — a require statement with no type, a type word, or a backtick type; anything else is an error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestMatchRequireKo(t *testing.T) {
	cases := []struct {
		in, field, typ, code string
	}{
		{"`f` 는 필수다", "f", "", ""},
		{"`f` 는 필수다, 타입 Currency", "f", "Currency", ""},
		{"`f` 필수다 타입 `a`.`T`", "f", "a.T", ""},
		{"`f` 는 필수다 extra", "", "", diag.CodeSyntax},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		req, err := matchRequireKo(toks, scan.Item{No: 1}, "t.md")
		if req.Field != c.field || req.Type != c.typ || codeOfKo(err) != c.code {
			t.Errorf("matchRequireKo(%q) = %+v, %v; want %s %s, code %q", c.in, req, err, c.field, c.typ, c.code)
		}
	}
}
