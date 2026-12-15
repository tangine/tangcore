//ff:func feature=tango type=parser control=sequence
//ff:what TestEndpointBodyAnchorsKo — struck skip, require/do dispatch, run/check rejected, and each error path
package ko

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestEndpointBodyAnchorsKo(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ep := &ast.Endpoint{}
		children := []scan.Item{
			{Text: "삭제됨", No: 1, Struck: true},
			{Text: "`사용자` 는 필수다", No: 2, Span: scan.Span{Off: 0, Len: 10}},
			{Text: "`온도 확인` 면 `f` 한다", No: 5, Span: scan.Span{Off: 30, Len: 10}},
			{Text: "`온도 확인` 이 아니면 `g` 한다", No: 6, Span: scan.Span{Off: 40, Len: 10}},
			{Text: "`a`.`h` 한다", No: 7, Span: scan.Span{Off: 50, Len: 10}},
		}
		anchors, err := endpointBodyAnchorsKo(ep, 0, children, "t.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(anchors) != 4 {
			t.Fatalf("anchors = %d, want 4", len(anchors))
		}
		if len(ep.Requires) != 1 || len(ep.Runs) != 0 || len(ep.Checks) != 0 || len(ep.Execs) != 3 {
			t.Fatalf("req=%d run=%d check=%d exec=%d", len(ep.Requires), len(ep.Runs), len(ep.Checks), len(ep.Execs))
		}
		// do statements anchor as slotKind 3 in source order.
		for i, want := range [][]int{{0, 0, 0}, {0, 3, 0}, {0, 3, 1}, {0, 3, 2}} {
			if got := anchors[i].Ref.Path; len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
				t.Errorf("anchor %d path = %v, want %v", i, got, want)
			}
		}
		if ep.Execs[0].Unless || !ep.Execs[1].Unless {
			t.Errorf("Unless = %v, %v, want false, true", ep.Execs[0].Unless, ep.Execs[1].Unless)
		}
		if ep.Execs[2].Node != "" || ep.Execs[2].Func.Alias != "a" {
			t.Errorf("unconditional do = %+v, want no condition and alias a", ep.Execs[2])
		}
	})

	t.Run("RequireError", func(t *testing.T) {
		ep := &ast.Endpoint{}
		children := []scan.Item{{Text: "`f` 는 필수다, 이상한말", No: 1}}
		if _, err := endpointBodyAnchorsKo(ep, 0, children, "t.md"); err == nil {
			t.Fatal("expected error for a malformed 필수다 tail")
		}
	})

	t.Run("RunCheckRejected", func(t *testing.T) {
		for _, text := range []string{"`물 붓기 가능` 진행한다", "`온도 확인` 판정한다"} {
			ep := &ast.Endpoint{Name: "e"}
			children := []scan.Item{{Text: text, No: 1}}
			_, err := endpointBodyAnchorsKo(ep, 0, children, "t.md")
			if err == nil || !strings.Contains(err.Error(), `t.md:1: 업무 "e": 진행한다·판정한다는 본문에서 받지 않는다 — do 문장의 조건에 사안 이름을 쓴다`) {
				t.Errorf("%q: err = %v, want the run/check rejection", text, err)
			}
		}
	})

	t.Run("MalformedRunError", func(t *testing.T) {
		ep := &ast.Endpoint{}
		children := []scan.Item{{Text: "진행한다", No: 1}}
		if _, err := endpointBodyAnchorsKo(ep, 0, children, "t.md"); err == nil {
			t.Fatal("expected error for a run clause missing its backtick name")
		}
	})

	t.Run("ExecError", func(t *testing.T) {
		ep := &ast.Endpoint{Name: "e"}
		children := []scan.Item{{Text: "`c` 면 `f` 로 되돌린다", No: 1}}
		if _, err := endpointBodyAnchorsKo(ep, 0, children, "t.md"); err == nil {
			t.Fatal("expected error for 되돌린다 in an 업무 body")
		}
	})

	t.Run("UnrecognizedError", func(t *testing.T) {
		ep := &ast.Endpoint{}
		children := []scan.Item{{Text: "알 수 없는 문장", No: 1}}
		if _, err := endpointBodyAnchorsKo(ep, 0, children, "t.md"); err == nil {
			t.Fatal("expected error for an unrecognized 업무 statement")
		}
	})
}
