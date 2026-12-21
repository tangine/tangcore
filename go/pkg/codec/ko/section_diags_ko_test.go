//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestSectionDiagsKo — unread lines, empty 주제, numbering, and names in one section
package ko

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestSectionDiagsKo(t *testing.T) {
	diags := func(name, body string) string {
		lines := scan.ScanLines([]byte(body))
		items, _ := scan.ScanItems(lines)
		var out []string
		for _, e := range sectionDiagsKo(scan.Section{Name: name, HeaderNo: 1, Lines: lines}, items, "t.md") {
			if e != nil {
				out = append(out, e.Error())
			}
		}
		return strings.Join(out, "\n")
	}
	if got := diags("주제", "- 이 문서는 `p` 의 `t` 이다\n"); got != "" {
		t.Errorf("clean subject: got %q", got)
	}
	if got := diags("주제", "\n"); !strings.Contains(got, "t.md:1: tangdown:주제 requires") {
		t.Errorf("empty subject: got %q", got)
	}
	got := diags("규칙", "- `a` 이다\n  - `b` 이다\n - `c` 이다\n메모\n2. `d` 이다\n- `e  f` 이다\n")
	for _, want := range []string{"list item indented 1, but its first sibling is indented 2", "unreadable line in tangdown section", "ordered list item numbered 2", "consecutive spaces in name"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
}
