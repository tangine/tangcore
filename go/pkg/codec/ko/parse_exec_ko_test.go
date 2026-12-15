//ff:func feature=tango type=parser control=sequence
//ff:what TestParseExecKo — do 한다/쓴다 / undo / run dispatch, 한 번만 once, certainty gate, retired 실행한다, non-exec passthrough
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestParseExecKo(t *testing.T) {
	t.Run("DoOnce", func(t *testing.T) {
		ex, ok, err := parseExecKo(scan.Item{Text: "`주문 접수` 면 한 번만 `팔`.`placeCup` 한다", No: 8}, "t.md")
		if err != nil || !ok {
			t.Fatalf("ok=%v err=%v", ok, err)
		}
		if ex.Kind != ast.DoExec || !ex.Once || ex.Node != "주문 접수" || ex.Func == nil || ex.Func.Alias != "팔" || ex.Func.Name != "placeCup" {
			t.Fatalf("got %+v func=%+v", ex, ex.Func)
		}
		if ex.Certainty != nil {
			t.Fatalf("unexpected certainty: %+v", ex.Certainty)
		}
	})

	t.Run("DoNoOnce", func(t *testing.T) {
		ex, _, err := parseExecKo(scan.Item{Text: "`추출 완료` 면 `기록`.`CoffeeStatus` 한다", No: 1}, "t.md")
		if err != nil || ex.Once {
			t.Fatalf("got %+v err=%v", ex, err)
		}
	})

	t.Run("Certainty", func(t *testing.T) {
		ex, _, err := parseExecKo(scan.Item{Text: "`승인 가능` 확신 75% 이상이면 `승인`.`Approve` 한다", No: 1}, "t.md")
		if err != nil {
			t.Fatalf("err=%v", err)
		}
		if ex.Certainty == nil || ex.Certainty.Op != "at least" || ex.Certainty.Percent != 75 || ex.Once {
			t.Fatalf("got %+v cert=%+v", ex, ex.Certainty)
		}
	})

	t.Run("Undo", func(t *testing.T) {
		ex, _, err := parseExecKo(scan.Item{Text: "`잔액 충분` 이면 `은행`.`refund` 로 되돌린다", No: 1}, "t.md")
		if err != nil {
			t.Fatalf("err=%v", err)
		}
		if ex.Kind != ast.UndoExec || ex.Node != "잔액 충분" || ex.Func == nil || ex.Func.Name != "refund" {
			t.Fatalf("got %+v", ex)
		}
	})

	t.Run("Run", func(t *testing.T) {
		ex, _, err := parseExecKo(scan.Item{Text: "`주문 접수` 면 `물 붓기 가능` 진행한다", No: 1}, "t.md")
		if err != nil {
			t.Fatalf("err=%v", err)
		}
		if ex.Kind != ast.RunExec || ex.Case != "물 붓기 가능" || ex.Node != "주문 접수" || ex.Func != nil {
			t.Fatalf("got %+v", ex)
		}
	})

	t.Run("DoWrite", func(t *testing.T) {
		ex, ok, err := parseExecKo(scan.Item{Text: "`X` 면 한 번만 {list: 맥락[\"list\"], key: \"money\"} 로 `math`.`Sum` 해서 {total: 맥락[\"total\"]}에 쓴다", No: 3}, "t.md")
		if err != nil || !ok {
			t.Fatalf("ok=%v err=%v", ok, err)
		}
		if ex.Kind != ast.DoExec || !ex.Once || len(ex.Outputs) != 1 || ex.Outputs[0].Key != "total" || ex.Outputs[0].Name != "total" || len(ex.Args) != 2 || ex.Args[1].Value != "money" || ex.Func.Name != "Sum" {
			t.Fatalf("got %+v", ex)
		}
	})

	t.Run("RetiredForms", func(t *testing.T) {
		for _, text := range []string{
			"`X` 면 `F` 실행한다",
			"`X` 면 `F` 한 번만 실행한다",
			"`X` 면 `F`을 `a`, `b` 로 실행한다",
		} {
			if _, ok, err := parseExecKo(scan.Item{Text: text, No: 1}, "t.md"); ok || err != nil {
				t.Errorf("%q: retired form must be unrecognized (ok=false, no error), got ok=%v err=%v", text, ok, err)
			}
		}
	})

	t.Run("NotExec", func(t *testing.T) {
		_, ok, err := parseExecKo(scan.Item{Text: "`X` 무효다", No: 1}, "t.md")
		if err != nil || ok {
			t.Fatalf("expected ok=false passthrough, ok=%v err=%v", ok, err)
		}
	})

	t.Run("Errors", func(t *testing.T) {
		bad := []string{
			"면 `F` 한다",         // do: missing node backtick
			"`X` 면 한다",         // do: missing function ref
			"`X` 면 `F` 쓴다",     // do: 쓴다 without 해서 {이름: 맥락["k"]} 에
			"`X` 면 `F` `Z` 한다", // do: trailing text after ref
			"면 `F` 로 되돌린다",     // undo: missing node backtick
			"`X` 면 되돌린다",       // undo: missing function ref
			"면 `C` 진행한다",       // run: missing node backtick
			"`X` 면 진행한다",       // run: missing case name
		}
		for _, text := range bad {
			if _, ok, err := parseExecKo(scan.Item{Text: text, No: 1}, "t.md"); err == nil || !ok {
				t.Errorf("%q: expected error (ok=%v err=%v)", text, ok, err)
			}
		}
	})
}
