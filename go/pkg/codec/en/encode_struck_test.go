//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestEncodeStruckProse — a struck list item is lowered to prose, not a statement
package en

import (
	"bytes"
	"testing"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestEncodeStruckProse encodes a case containing a `~~...~~` struck item and
// asserts the struck line is covered by a ProseBlock (not a StmtBlock, matching the
// parser's filterStruck), so the StmtBlock count still equals the five real AST
// terminals and the tiling holds.
func TestEncodeStruckProse(t *testing.T) {
	src := []byte("## tangdown:Subject\n" +
		"- this document is `x` of `p`\n" +
		"\n" +
		"## tangdown:Cases\n" +
		"- in case of `c`\n" +
		"  1. `r` is a general rule using `p`.`fn`\n" +
		"  2. ~~commented out~~\n" +
		"\n" +
		"## tangdown:Provides\n" +
		"- provides `e`\n" +
		"  1. do `p`.`act` when `c`\n")

	d, err := ENCodec{}.Encode(src, "struck.md")
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	stmts := 0
	for _, b := range d.Blocks {
		if b.Kind == doc.StmtBlock {
			stmts++
		}
	}
	if stmts != 5 { // Subject + case + node + endpoint + endpoint do
		t.Errorf("StmtBlocks = %d, want 5", stmts)
	}

	needle := []byte("~~commented out~~")
	inProse := false
	for _, b := range d.Blocks {
		if b.Kind != doc.ProseBlock {
			continue
		}
		seg := d.Source[b.Span.Off : b.Span.Off+b.Span.Len]
		if bytes.Contains(seg, needle) {
			inProse = true
		}
	}
	if !inProse {
		t.Error("struck item was not lowered into a ProseBlock")
	}
}
