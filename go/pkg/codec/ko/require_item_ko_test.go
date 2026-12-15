//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestRequireItemKo — an item holding 필수다 is a require statement; an untokenizable item or one without 필수다 is not
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestRequireItemKo(t *testing.T) {
	cases := []struct {
		in, field string
		ok        bool
		code      string
	}{
		{"`f` 는 필수다", "f", true, ""},
		{"`f` 는 필수다 extra", "", true, diag.CodeSyntax},
		{"`F` 한다", "", false, ""},
		{"`f 는 필수다", "", false, ""},
	}
	for _, c := range cases {
		req, ok, err := requireItemKo(scan.Item{Text: c.in, No: 1}, "t.md")
		if req.Field != c.field || ok != c.ok || codeOfKo(err) != c.code {
			t.Errorf("requireItemKo(%q) = %+v, %v, %v; want %s, %v, code %q", c.in, req, ok, err, c.field, c.ok, c.code)
		}
	}
}
