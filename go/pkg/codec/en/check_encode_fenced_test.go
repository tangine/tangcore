//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what checkEncodeFenced — encode src and assert wantSections SectionBlocks plus a byte-identical mode-1 render
package en

import (
	"bytes"
	"testing"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// checkEncodeFenced encodes src, then checks the SectionBlock count against
// wantSections and that RenderVerbatim reproduces src byte-for-byte.
func checkEncodeFenced(t *testing.T, src string, wantSections int) {
	t.Helper()
	d, err := ENCodec{}.Encode([]byte(src), "f.md")
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	sections := 0
	for _, b := range d.Blocks {
		if b.Kind == doc.SectionBlock {
			sections++
		}
	}
	if sections != wantSections {
		t.Errorf("SectionBlocks = %d, want %d", sections, wantSections)
	}
	if !bytes.Equal(doc.RenderVerbatim(d), []byte(src)) {
		t.Errorf("RenderVerbatim is not byte-identical to source")
	}
}
