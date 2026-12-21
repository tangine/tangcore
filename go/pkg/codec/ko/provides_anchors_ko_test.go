//ff:func feature=tangdown type=parser control=sequence
//ff:what TestProvidesAnchorsKo — numbered-body check, struck item skipped, valid endpoint with body delegation, head parse error, body error propagated
package ko

import (
	"strings"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestProvidesAnchorsKo(t *testing.T) {
	t.Run("StruckSkippedThenValidWithBody", func(t *testing.T) {
		a := &ast.Document{}
		items := []scan.Item{
			{Text: "`old` 를 한다면", No: 1, Struck: true},
			{
				Text: "`주문 접수` 를 한다면",
				No:   2,
				Children: []scan.Item{
					{Ordered: true, Text: "`사용자` 는 필수다", No: 3},
					{Ordered: true, Text: "`컵 놓기 가능` 이 아니면 `f` 한다", No: 4},
				},
			},
		}
		anchors, err := providesAnchorsKo(a, items, "t.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(a.Provides) != 1 || a.Provides[0].Name != "주문 접수" {
			t.Fatalf("provides = %+v", a.Provides)
		}
		if len(a.Provides[0].Requires) != 1 || len(a.Provides[0].Execs) != 1 {
			t.Fatalf("endpoint body = %+v", a.Provides[0])
		}
		// head anchor (ei=0) + require body anchor + do body anchor
		if len(anchors) != 3 {
			t.Fatalf("anchors = %+v", anchors)
		}
		if anchors[0].Ref.Sec != tangine.SectionProvides || len(anchors[0].Ref.Path) != 1 || anchors[0].Ref.Path[0] != 0 {
			t.Fatalf("anchors[0].Ref = %+v", anchors[0].Ref)
		}
		if len(anchors[1].Ref.Path) != 3 || anchors[1].Ref.Path[1] != 0 {
			t.Fatalf("anchors[1].Ref = %+v", anchors[1].Ref)
		}
		if len(anchors[2].Ref.Path) != 3 || anchors[2].Ref.Path[1] != 3 {
			t.Fatalf("anchors[2].Ref = %+v", anchors[2].Ref)
		}
	})

	t.Run("HeadParseError", func(t *testing.T) {
		a := &ast.Document{}
		items := []scan.Item{{Text: "이름없음", No: 1}}
		if _, err := providesAnchorsKo(a, items, "t.md"); err == nil {
			t.Fatal("expected error propagated from parseEndpointKo")
		}
	})

	t.Run("BodyError", func(t *testing.T) {
		a := &ast.Document{}
		items := []scan.Item{
			{
				Text: "`주문 접수` 를 한다면",
				No:   1,
				Children: []scan.Item{
					{Ordered: true, Text: "알 수 없는 문장", No: 2},
				},
			},
		}
		if _, err := providesAnchorsKo(a, items, "t.md"); err == nil {
			t.Fatal("expected error propagated from endpointBodyAnchorsKo")
		}
	})

	t.Run("UnorderedBody", func(t *testing.T) {
		a := &ast.Document{}
		items := []scan.Item{
			{
				Text: "`주문 접수` 를 한다면",
				No:   1,
				Children: []scan.Item{
					{Text: "삭제됨", No: 2, Struck: true},
					{Text: "`사용자` 는 필수다", No: 3},
				},
			},
		}
		_, err := providesAnchorsKo(a, items, "t.md")
		if err == nil || !strings.Contains(err.Error(), "t.md:3: 업무 본문 항목") || strings.Contains(err.Error(), "t.md:2:") {
			t.Fatalf("err = %v, want the numbered-list error for line 3 only", err)
		}
	})
}
