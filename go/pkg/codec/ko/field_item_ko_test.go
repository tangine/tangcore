//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestFieldItemKo — a field takes a type word or a backtick reference; an unclosed delimiter, no 가진다, or a broken form is an error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestFieldItemKo(t *testing.T) {
	cases := []struct {
		in, name, typ, code string
	}{
		{"`a` 를 가진다, 타입 string", "a", "string", ""},
		{"`b` 가진다 타입 `p`.`T`", "b", "p.T", ""},
		{"`a 를 가진다, 타입 string", "", "", diag.CodeSyntax},
		{"`a` 는 문자열이다", "", "", diag.CodeUnknownStatement},
		{"`a` 를 가진다", "", "", diag.CodeSyntax},
	}
	for _, c := range cases {
		f, err := fieldItemKo(scan.Item{Text: c.in, No: 3}, "t.md")
		if codeOfKo(err) != c.code || f.Name != c.name || f.Type != c.typ {
			t.Errorf("fieldItemKo(%q) = %+v, %v; want %s %s, code %q", c.in, f, err, c.name, c.typ, c.code)
		}
	}
}
