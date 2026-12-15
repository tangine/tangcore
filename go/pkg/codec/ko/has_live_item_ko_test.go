//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestHasLiveItemKo — at least one non-struck item
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestHasLiveItemKo(t *testing.T) {
	cases := []struct {
		items []scan.Item
		want  bool
	}{
		{nil, false},
		{[]scan.Item{{Struck: true}}, false},
		{[]scan.Item{{Struck: true}, {}}, true},
	}
	for i, c := range cases {
		if got := hasLiveItemKo(c.items); got != c.want {
			t.Errorf("case %d: got %v, want %v", i, got, c.want)
		}
	}
}
