//ff:func feature=tango type=parser control=sequence
//ff:what TestRefAtKo — refAtKo reads the name token's reference and places its span
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// TestRefAtKo checks the reference and span refAtKo returns.
func TestRefAtKo(t *testing.T) {
	it := scan.Item{Text: "`a`.`b` x", No: 4, Col: 2}
	ref := refAtKo(it, tokKo{Kind: tkNameKo, Parts: []string{"a", "b"}, Off: 0, End: 7})
	if ref.Span != spanKo(4, 2, 9) || ref.Name != "b" {
		t.Errorf("refAtKo = %+v", ref)
	}
}
