//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFenceMask — tests fenceMask over closed, unclosed, tilde, and length-mismatched fences
package scan

import (
	"reflect"
	"testing"
)

func TestFenceMask(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want []bool
	}{
		{"no fence", "a\nb\n", []bool{false, false}},
		{"closed backtick", "a\n```\n## tangdown:X\n```\nb\n", []bool{false, true, true, true, false}},
		{"tilde with info", "~~~md\nx\n~~~\n", []bool{true, true, true}},
		{"longer opener needs long closer", "````\n```\n````\nz\n", []bool{true, true, true, false}},
		{"unclosed runs to EOF", "```\nx\ny\n", []bool{true, true, true}},
		{"closer with text is content", "```\n``` x\n```\n", []bool{true, true, true}},
	}
	for _, c := range cases {
		got := fenceMask(ScanLines([]byte(c.src)))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: fenceMask = %v, want %v", c.name, got, c.want)
		}
	}
}
