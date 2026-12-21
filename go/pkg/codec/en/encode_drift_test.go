//ff:func feature=tangdown type=parser control=sequence
//ff:what TestEncodeDrift — a nested line under a require is rejected (by the parser, ahead of the collectAnchors drift guard)
package en

import (
	"strings"
	"testing"
)

// TestEncodeDrift feeds Encode a nested line under a Cases `requires` item. The
// parser used to drop such a child silently and the scanner then hit it as an item
// with no AST ref (a collectAnchors drift error); the parser now rejects it first
// ("takes no nested items"), so the drift guard is never the user-facing error.
// Either way Encode must fail without returning a Doc.
func TestEncodeDrift(t *testing.T) {
	src := []byte("## tangdown:Subject\n" +
		"- this document is `x` of `p`\n" +
		"## tangdown:Cases\n" +
		"- in case of `c`\n" +
		"  1. `q` is required\n" +
		"    - orphaned nested line under a require\n")
	d, err := ENCodec{}.Encode(src, "drift.md")
	if err == nil {
		t.Fatal("Encode accepted an orphaned nested line under a require with no AST ref")
	}
	if !strings.Contains(err.Error(), "takes no nested items") {
		t.Fatalf("Encode error = %v, want the parser's takes-no-nested-items error", err)
	}
	if d != nil {
		t.Fatalf("Encode returned a Doc alongside an error: %+v", d)
	}
}
