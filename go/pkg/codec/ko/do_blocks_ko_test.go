//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestDoBlocksKo — the argument and output blocks are each optional; an empty or bad argument block and a bad output block are errors
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestDoBlocksKo(t *testing.T) {
	block := func(s string) []tokKo { return []tokKo{{Kind: tkBlockKo, Text: s}} }
	cases := []struct {
		name         string
		args, out    string
		nargs, nouts int
		code         string
	}{
		{"none", "", "", 0, 0, ""},
		{"both", "{a: 1}", "{s: 맥락[\"s\"]}", 1, 1, ""},
		{"empty args", "{}", "", 0, 0, diag.CodeArgBlock},
		{"bad args", "{a}", "", 0, 0, diag.CodeArgBlock},
		{"bad out", "", "{s}", 0, 0, diag.CodeArgBlock},
	}
	for _, c := range cases {
		caps := map[string][]tokKo{}
		if c.args != "" {
			caps["args"] = block(c.args)
		}
		if c.out != "" {
			caps["out"] = block(c.out)
		}
		args, outs, err := doBlocksKo(caps, scan.Item{No: 1}, "t.md")
		if codeOfKo(err) != c.code || len(args) != c.nargs || len(outs) != c.nouts {
			t.Errorf("%s: doBlocksKo = %d args, %d outs, %v; want %d, %d, code %q", c.name, len(args), len(outs), err, c.nargs, c.nouts, c.code)
		}
	}
}
