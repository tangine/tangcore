//ff:func feature=tangdown type=parser control=sequence
//ff:what TestSubjectAnchorsKo — struck item skipped, valid item sets Subject and anchors, parse error propagated
package ko

import (
	"strings"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestSubjectAnchorsKo(t *testing.T) {
	t.Run("StruckSkipped", func(t *testing.T) {
		a := &ast.Document{}
		items := []scan.Item{{Text: "이 문서는 `p` 의 `x` 이다", No: 1, Struck: true}}
		anchors, err := subjectAnchorsKo(a, items, "t.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if anchors != nil || a.Subject != "" {
			t.Fatalf("anchors=%+v subject=%q, want empty", anchors, a.Subject)
		}
	})

	t.Run("Valid", func(t *testing.T) {
		a := &ast.Document{}
		items := []scan.Item{{Text: "이 문서는 `p` 의 `아메리카노` 이다", No: 1}}
		anchors, err := subjectAnchorsKo(a, items, "t.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if a.Subject != "아메리카노" {
			t.Fatalf("subject = %q", a.Subject)
		}
		if len(anchors) != 1 || anchors[0].Ref.Sec != tangine.SectionSubject || anchors[0].Ref.Path != nil {
			t.Fatalf("anchors = %+v", anchors)
		}
	})

	t.Run("ParseError", func(t *testing.T) {
		a := &ast.Document{}
		items := []scan.Item{{Text: "이 문서는 x 이다", No: 1}}
		if _, err := subjectAnchorsKo(a, items, "t.md"); err == nil {
			t.Fatal("expected error propagated from parseSubjectKo")
		}
	})
	t.Run("SecondItemAfterFailedFirst", func(t *testing.T) {
		a := &ast.Document{}
		items := []scan.Item{{Text: "이 문서는 x 이다", No: 1}, {Text: "이 문서는 `p` 의 `y` 이다", No: 2}}
		_, err := subjectAnchorsKo(a, items, "t.md")
		if err == nil || !strings.Contains(err.Error(), "t.md:2: tangdown:주제 takes exactly one item") {
			t.Fatalf("got %v, want the second item rejected even after a failed first", err)
		}
		if a.Subject != "" {
			t.Fatalf("subject = %q, want empty", a.Subject)
		}
	})
}
