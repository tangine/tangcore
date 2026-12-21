//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestUnreadLines — tests UnreadLines flags unmarked, foreign-marker, and shallow-indent lines
package scan

import (
	"reflect"
	"testing"
)

func TestUnreadLines(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []int
	}{
		{"clean", "- a\n  - b\n\n- c\n", nil},
		{"prose", "- a\nnote\n", []int{2}},
		{"markers", "* a\n+ b\n-x\n-\tc\n1) d\n- e\n", []int{1, 2, 3, 4, 5}},
		{"hash line", "- a\n#2 note\n- b\n", []int{2}},
		{"shallow top", "  - a\n- b\n", []int{2}},
		{"shallow child", "- a\n    - b\n  - c\n", []int{3}},
		{"struck kept", "- ~~a~~\n", nil},
	}
	for _, c := range cases {
		lines := ScanLines([]byte(c.src))
		items, _ := ScanItems(lines)
		var got []int
		for _, ln := range UnreadLines(lines, items) {
			got = append(got, ln.No)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: UnreadLines = %v, want %v", c.name, got, c.want)
		}
	}
}
