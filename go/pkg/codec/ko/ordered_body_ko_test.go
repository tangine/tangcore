//ff:func feature=tango type=parser control=sequence
//ff:what TestOrderedBodyKo — numbered and struck children pass, each `- ` child is reported
package ko

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestOrderedBodyKo checks orderedBodyKo: numbered items and struck items are
// accepted, and every non-struck `- ` item yields one error naming the owner.
func TestOrderedBodyKo(t *testing.T) {
	if errs := orderedBodyKo(nil, "사안", "t.md"); len(errs) != 0 {
		t.Fatalf("empty body: %v", errs)
	}
	children := []scan.Item{
		{Text: "a", No: 1, Ordered: true, Index: 1},
		{Text: "b", No: 2},
		{Text: "c", No: 3, Struck: true},
		{Text: "d", No: 4},
	}
	errs := orderedBodyKo(children, "업무", "t.md")
	if len(errs) != 2 {
		t.Fatalf("errs = %v, want 2", errs)
	}
	if !strings.HasPrefix(errs[0].Error(), `t.md:2: 업무 본문 항목 "b" 은 번호 목록`) || !strings.HasPrefix(errs[1].Error(), "t.md:4: ") {
		t.Errorf("errs = %v", errs)
	}
}
