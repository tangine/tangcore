//ff:func feature=tango type=parser control=sequence
//ff:what TestRuleSettledKo — a rule line parses; one with trailing text is a trailing-text error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestRuleSettledKo parses a host rule and the same line with trailing text
// (the trailOrMissKo retry calls the closure).
func TestRuleSettledKo(t *testing.T) {
	line := "`n` 은 {value: 맥락[\"x\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다"
	if r, err := ruleSettledKo(scan.Item{Text: line, No: 1}, "t.md"); err != nil || r.Name != "n" {
		t.Errorf("rule = %+v, %v", r, err)
	}
	_, err := ruleSettledKo(scan.Item{Text: line + " 덧붙임", No: 1}, "t.md")
	if pe, ok := err.(*posErrorKo); !ok || pe.Code != diag.CodeTrailingText {
		t.Errorf("trailing text: err = %v, want %s", err, diag.CodeTrailingText)
	}
}
