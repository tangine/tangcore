//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestMatchChainKo — a chain of three or more distinct names desugars; a broken form, a repeat, or two names is an error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestMatchChainKo(t *testing.T) {
	cases := []struct {
		in    string
		edges int
		code  string
	}{
		{"`A` > `B` > `C` 순서로 배제한다", 3, ""},
		{"`A` `B` `C` 순서로 배제한다", 0, diag.CodeSyntax},
		{"`A` > `B` > `A` 순서로 배제한다", 0, diag.CodeSupersedeChain},
		{"`A` > `B` 순서로 배제한다", 0, diag.CodeSupersedeChain},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		edges, err := matchChainKo(toks, scan.Item{No: 1}, "t.md")
		if len(edges) != c.edges || codeOfKo(err) != c.code {
			t.Errorf("matchChainKo(%q) = %d edges, %v; want %d, code %q", c.in, len(edges), err, c.edges, c.code)
		}
	}
}
