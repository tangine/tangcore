//ff:func feature=tangdown type=util control=sequence
//ff:what TestFromWireSpan — fromWireSpan widens a wire tangine.Span's Off/Len into a doc.Span, dropping the TID
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestFromWireSpan checks the straight-line widening: Off and Len carry over
// and a value past 32 bits is reported, not truncated.
func TestFromWireSpan(t *testing.T) {
	got, err := fromWireSpan(tangine.Span{Off: 12, Len: 34})
	want := doc.Span{Off: 12, Len: 34}
	if err != nil || got != want {
		t.Errorf("fromWireSpan = %+v %v, want %+v", got, err, want)
	}
	if _, err := fromWireSpan(tangine.Span{Off: 1 << 32}); err == nil {
		t.Error("offset past 32 bits: want error")
	}
	if _, err := fromWireSpan(tangine.Span{Len: 1 << 32}); err == nil {
		t.Error("length past 32 bits: want error")
	}
}
