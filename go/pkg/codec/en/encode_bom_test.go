//ff:func feature=tangdown type=parser control=sequence
//ff:what TestEncodeBOM — a leading UTF-8 BOM is ignored for parsing and kept in the byte-identical mode-1 render
package en

import "testing"

// TestEncodeBOM encodes a document that starts with a UTF-8 BOM right before
// the `## tangdown:Subject` header: both sections must be found (the BOM is not
// part of the header text) and the BOM must survive the verbatim render.
func TestEncodeBOM(t *testing.T) {
	checkEncodeFenced(t, "\uFEFF## tangdown:Subject\n- this document is `t` of `p`\n\n## tangdown:Cases\n- in case of `c`\n  1. `a` is a general rule\n", 2)
}
