//ff:func feature=tangdown type=parser control=sequence
//ff:what bareBlock — the error for a do statement's {…} block written without the keyword that marks it
package parser

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// bareBlock reports a {…} block at the start of rest that no 'with' or 'into'
// introduces (TGP-019, as KO's block without 로/으로, 해서 or 에 쓴다). Any
// other rest is no error.
func bareBlock(rest, path string, line int) error {
	if !strings.HasPrefix(trimStart(rest), "{") {
		return nil
	}
	return errAt(path, line, diag.CodeArgBlock, "a {…} block in a do statement needs 'with' before it (an argument block) or 'into' (an output block)")
}
