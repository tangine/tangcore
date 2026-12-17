//ff:func feature=tango type=parser control=sequence
//ff:what TestCaseBodyAnchorsKo — struck skip, per-kind slot counters, and error propagation
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestCaseBodyAnchorsKo(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		c := &ast.Case{Name: "c"}
		children := []scan.Item{
			{Text: "삭제됨", No: 1, Struck: true},
			{Text: "`사용자` 는 필수다", No: 2, Ordered: true, Span: scan.Span{Off: 0, Len: 10}},
			{Text: "`인증` 은 일반 규칙이다", No: 3, Ordered: true, Span: scan.Span{Off: 10, Len: 10}},
			{Text: "`컵 없음` 이면 `주문 접수` 무효다", No: 4, Ordered: true, Span: scan.Span{Off: 20, Len: 10}},
			{Text: "`컵 없음` 이면 `주문 접수` 배제한다", No: 6, Ordered: true, Span: scan.Span{Off: 40, Len: 10}},
		}
		anchors, err := caseBodyAnchorsKo(c, 0, children, "t.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(anchors) != 4 {
			t.Fatalf("anchors = %d, want 4", len(anchors))
		}
		if len(c.Requires) != 1 || len(c.Nodes) != 1 || len(c.Attacks) != 1 || len(c.Execs) != 0 || len(c.Supersedes) != 1 {
			t.Fatalf("counts req=%d node=%d atk=%d exec=%d sup=%d", len(c.Requires), len(c.Nodes), len(c.Attacks), len(c.Execs), len(c.Supersedes))
		}
		// slotKind order is Require·Node·Attack·Supersede (0, 1, 2, 4), matching child order.
		for i, want := range []int{0, 1, 2, 4} {
			if p := anchors[i].Ref.Path; p[0] != 0 || p[1] != want || p[2] != 0 {
				t.Errorf("anchor %d path = %v, want [0 %d 0]", i, p, want)
			}
		}
	})

	t.Run("Error", func(t *testing.T) {
		c := &ast.Case{}
		children := []scan.Item{{Text: "알 수 없는 문장", No: 1}}
		if _, err := caseBodyAnchorsKo(c, 0, children, "t.md"); err == nil {
			t.Fatal("expected error for an unrecognized case-body statement")
		}
	})
}
