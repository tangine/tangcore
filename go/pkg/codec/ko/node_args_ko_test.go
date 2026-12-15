//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestNodeArgsKo — no block is no argument; one block parses; an empty block, a bad block, or two blocks is an error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestNodeArgsKo(t *testing.T) {
	block := func(s string) tokKo { return tokKo{Kind: tkBlockKo, Text: s} }
	cases := []struct {
		name   string
		blocks []tokKo
		n      int
		code   string
	}{
		{"none", nil, 0, ""},
		{"one", []tokKo{block("{a: 1, b: 2}")}, 2, ""},
		{"empty", []tokKo{block("{}")}, 0, diag.CodeArgBlock},
		{"bad", []tokKo{block("{a}")}, 0, diag.CodeArgBlock},
		{"two", []tokKo{block("{a: 1}"), block("{b: 1}")}, 0, diag.CodeArgBlock},
	}
	for _, c := range cases {
		args, err := nodeArgsKo(c.blocks, scan.Item{No: 1}, "t.md")
		if len(args) != c.n || codeOfKo(err) != c.code {
			t.Errorf("%s: nodeArgsKo = %d args, %v; want %d, code %q", c.name, len(args), err, c.n, c.code)
		}
	}
}
