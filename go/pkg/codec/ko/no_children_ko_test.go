//ff:func feature=tangdown type=parser control=sequence
//ff:what TestNoChildrenKo — first live nested item reported with its parent statement
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestNoChildrenKo(t *testing.T) {
	parent := scan.Item{Text: "p", No: 1, Children: []scan.Item{{Text: "s", No: 2, Struck: true}, {Text: "a", No: 3}, {Text: "b", No: 4}}}
	err := noChildrenKo(parent, "t.md")
	want := `t.md:3: unexpected nested item "a": the statement at line 1 ("p") takes no nested items`
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
	if err := noChildrenKo(scan.Item{No: 1, Children: []scan.Item{{Struck: true}}}, "t.md"); err != nil {
		t.Fatalf("struck-only children: got %v", err)
	}
}
