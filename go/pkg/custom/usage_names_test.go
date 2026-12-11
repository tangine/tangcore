//ff:func feature=custom type=test control=iteration dimension=1
//ff:what usageNames — 바른 Usage는 in·out 이름(빈 Usage는 nil), ParseUsage 오류는 그 문구, rule의 out:은 무효(do는 받음)
package custom

import (
	"slices"
	"strings"
	"testing"
)

func TestUsageNames(t *testing.T) {
	cases := []struct {
		usage   string
		kind    Kind
		in, out []string
		bad     string
	}{
		{"", KindRule, nil, nil, ""},
		{"in:\n  order-id: string\n", KindRule, []string{"order-id"}, nil, ""},
		{"out:\n  fee: int64\n", KindDo, nil, []string{"fee"}, ""},
		{"out:\n  fee: int64\n", KindRule, nil, nil, "a rule has no out:"},
		{"in:\n  list: []string\n", KindDo, nil, nil, "usage:"},
		{"just text", "", nil, nil, "top level"},
	}
	for _, c := range cases {
		in, out, bad := usageNames(c.usage, c.kind)
		if !slices.Equal(in, c.in) || !slices.Equal(out, c.out) || (bad == "") != (c.bad == "") || !strings.Contains(bad, c.bad) {
			t.Errorf("%q %s: %v %v %q", c.usage, c.kind, in, out, bad)
		}
	}
}
