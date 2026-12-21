//ff:func feature=tangdown type=parser control=sequence
//ff:what TestDefItemKoStringListChildren — a string-list definition with child items is a no-nested-items error
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// TestDefItemKoStringListChildren covers defItemKo's child-fields error for a
// JSON string array definition.
func TestDefItemKoStringListChildren(t *testing.T) {
	it := scan.Item{Text: "`x` 는 [\"a\"]을 뜻한다", No: 1, Children: []scan.Item{{Text: "`a` 를 가진다", No: 2}}}
	if _, err := defItemKo(it, "t.md"); codeOfKo(err) != diag.CodeNoNestedItems {
		t.Errorf("err = %v, want %s", err, diag.CodeNoNestedItems)
	}
}
