//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestSiblingIndentKo — first-sibling indent of the group a dropped line fell into
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestSiblingIndentKo(t *testing.T) {
	flat := []scan.Item{
		{No: 1, Indent: 0},
		{No: 2, Indent: 4},
		{No: 3, Indent: 4},
		{No: 9, Indent: 2},
	}
	cases := []struct{ no, indent, want int }{
		{4, 2, 4},
		{4, 0, 0},
		{0, 2, 2},
		{4, 6, 6},
	}
	for _, c := range cases {
		if got := siblingIndentKo(flat, c.no, c.indent); got != c.want {
			t.Errorf("siblingIndentKo(no=%d, indent=%d) = %d, want %d", c.no, c.indent, got, c.want)
		}
	}
}
