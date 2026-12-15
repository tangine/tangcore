//ff:func feature=tango type=parser control=sequence
//ff:what TestDefSpecKo — no tail is no spec, ', 타입 `a`.`T`' is the spec, anything else is trailing text
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestDefSpecKo(t *testing.T) {
	if ref, err := defSpecKo(nil, scan.Item{No: 1}, "t.md"); ref != nil || err != nil {
		t.Errorf("defSpecKo(nil) = %v, %v; want nil, nil", ref, err)
	}
	toks, _ := tokenizeKo(", 타입 `a`.`T`")
	if ref, err := defSpecKo(toks, scan.Item{No: 1}, "t.md"); err != nil || ref == nil || ref.Alias != "a" || ref.Name != "T" {
		t.Errorf("defSpecKo(spec) = %v, %v; want a.T", ref, err)
	}
	toks, _ = tokenizeKo("그리고 더")
	if _, err := defSpecKo(toks, scan.Item{No: 1}, "t.md"); codeOfKo(err) != diag.CodeTrailingText {
		t.Errorf("defSpecKo(trailing) err = %v, want %s", err, diag.CodeTrailingText)
	}
}
