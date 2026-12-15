//ff:func feature=tango type=parser control=sequence
//ff:what TestBodyChildKo — bodyChildKo reads a 필수다 line as a require and anything else as an exec
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestBodyChildKo covers both branches of bodyChildKo.
func TestBodyChildKo(t *testing.T) {
	req, _, isReq, err := bodyChildKo(scan.Item{Text: "`사용자` 는 필수다", No: 1}, "업무", "t.md")
	if !isReq || err != nil || req.Field != "사용자" {
		t.Errorf("require = %+v, %v, %v", req, isReq, err)
	}
	_, ex, isReq, err := bodyChildKo(scan.Item{Text: "`F` 한다", No: 1}, "업무", "t.md")
	if isReq || err != nil || ex.Func == nil || ex.Func.Name != "F" {
		t.Errorf("exec = %+v, %v, %v", ex, isReq, err)
	}
}
