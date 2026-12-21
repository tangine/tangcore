//ff:func feature=tangdown type=parser control=sequence
//ff:what TestTokSpanKo — tokSpanKo offsets the token by the item's column
package ko

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

// TestTokSpanKo checks the span tokSpanKo returns.
func TestTokSpanKo(t *testing.T) {
	if got := tokSpanKo(scan.Item{No: 7, Col: 4}, tokKo{Off: 2, End: 5}); got != spanKo(7, 6, 9) {
		t.Errorf("tokSpanKo = %+v", got)
	}
}
