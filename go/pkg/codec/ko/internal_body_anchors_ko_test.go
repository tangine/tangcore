//ff:func feature=tango type=parser control=sequence
//ff:what TestInternalBodyAnchorsKo — struck skip, do statements anchored {Internal,[ii,3,si]}, run/check and unrecognized errors
package ko

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestInternalBodyAnchorsKo(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		in := &ast.Internal{Line: 1}
		children := []scan.Item{
			{Text: "삭제됨", No: 1, Struck: true},
			{Text: "`물 붓기 가능` 면 한 번만 `팔`.`붓기` 한다", No: 2, Span: scan.Span{Off: 0, Len: 10}},
			{Text: "`f` 한다", No: 3, Span: scan.Span{Off: 10, Len: 10}},
		}
		anchors, err := internalBodyAnchorsKo(in, 4, children, "t.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(anchors) != 2 || len(in.Execs) != 2 || len(in.Runs) != 0 || len(in.Checks) != 0 {
			t.Fatalf("anchors = %d, execs = %d, runs = %d, checks = %d", len(anchors), len(in.Execs), len(in.Runs), len(in.Checks))
		}
		for i, a := range anchors {
			if p := a.Ref.Path; len(p) != 3 || p[0] != 4 || p[1] != 3 || p[2] != i {
				t.Errorf("anchor %d path = %v, want [4 3 %d]", i, p, i)
			}
		}
		if e := in.Execs[0]; e.Node != "물 붓기 가능" || !e.Once || e.Func.Alias != "팔" {
			t.Errorf("exec 0 = %+v", e)
		}
		if e := in.Execs[1]; e.Node != "" || e.Func.Name != "f" {
			t.Errorf("exec 1 = %+v", e)
		}
	})

	t.Run("RunCheckRejected", func(t *testing.T) {
		for _, text := range []string{"`물 붓기 가능` 진행한다", "`온도 확인` 판정한다"} {
			in := &ast.Internal{Line: 7}
			_, err := internalBodyAnchorsKo(in, 0, []scan.Item{{Text: text, No: 8}}, "t.md")
			if err == nil || !strings.Contains(err.Error(), "t.md:8: 내부 7행: 진행한다·판정한다는 본문에서 받지 않는다") {
				t.Errorf("%q: err = %v, want the run/check rejection", text, err)
			}
		}
	})

	t.Run("MalformedError", func(t *testing.T) {
		in := &ast.Internal{}
		children := []scan.Item{{Text: "진행한다", No: 1}}
		if _, err := internalBodyAnchorsKo(in, 0, children, "t.md"); err == nil {
			t.Fatal("expected error for a run clause missing its backtick name")
		}
	})

	t.Run("UnrecognizedError", func(t *testing.T) {
		in := &ast.Internal{Line: 2}
		children := []scan.Item{{Text: "알 수 없는 문장", No: 3}}
		_, err := internalBodyAnchorsKo(in, 0, children, "t.md")
		if err == nil || !strings.Contains(err.Error(), `t.md:3: 내부 2행: 알 수 없는 문장: "알 수 없는 문장"`) {
			t.Fatalf("err = %v, want the unrecognized-statement error", err)
		}
	})
}
