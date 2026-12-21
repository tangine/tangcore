//ff:func feature=tangdown type=util control=sequence
//ff:what TestProseWords — proseWords encodes a PROSE record and rejects a span the width cannot hold
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestProseWords checks the PROSE record carries the span, and that a span past
// the declared 1-word SPAN width is an error rather than a truncation.
func TestProseWords(t *testing.T) {
	cps := controlsOf(t, proseWords(testEnc(nil), doc.Span{Off: 10, Len: 20}))
	if len(cps) != 1 || cps[0].Code != tangine.ControlProse || cps[0].Span == nil || cps[0].Span.Off != 10 || cps[0].Span.Len != 20 {
		t.Fatalf("got %+v, want one PROSE 10+20", cps)
	}
	e := testEnc(nil)
	if ws := proseWords(e, doc.Span{Off: 0x10000, Len: 1}); ws != nil || e.err == nil {
		t.Fatal("span past the SPAN width: want a recorded error")
	}
}
