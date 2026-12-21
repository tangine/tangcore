//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestUnreadLineErrKo — dropped well-formed items report indents; other lines report the reason
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestUnreadLineErrKo(t *testing.T) {
	cases := []struct {
		text    string
		sibling int
		want    string
	}{
		{" - `a` 이다", 2, `t.md:5: list item indented 1, but its first sibling is indented 2: "- ` + "`a`" + ` 이다"`},
		{"메모", 0, `t.md:5: unreadable line in tangdown section: not a list item (text inside a tangdown section must be "- " or "N. " items): "메모"`},
	}
	for _, c := range cases {
		err := unreadLineErrKo(scan.Line{No: 5, Text: c.text}, c.sibling, "t.md")
		if err == nil || err.Error() != c.want {
			t.Errorf("unreadLineErrKo(%q) = %v, want %q", c.text, err, c.want)
		}
	}
}
