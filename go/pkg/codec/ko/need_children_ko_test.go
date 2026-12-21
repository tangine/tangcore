//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestNeedChildrenKo — error at the statement line unless a live child exists
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestNeedChildrenKo(t *testing.T) {
	cases := []struct {
		kids []scan.Item
		want string
	}{
		{[]scan.Item{{No: 2}}, ""},
		{[]scan.Item{{No: 2, Struck: true}}, "t.md:1: body needed"},
		{nil, "t.md:1: body needed"},
	}
	for i, c := range cases {
		err := needChildrenKo(scan.Item{No: 1, Children: c.kids}, "body needed", "t.md")
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("case %d: got %q, want %q", i, got, c.want)
		}
	}
}
