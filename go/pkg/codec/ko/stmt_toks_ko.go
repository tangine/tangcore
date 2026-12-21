//ff:func feature=tangdown type=parser control=sequence
//ff:what stmtToksKo — tokenize a statement item, reporting an unclosed delimiter as TGP-014
package ko

import (
	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// stmtToksKo splits the item's text into delimiter units (tokenizeKo). A
// backtick, quote, brace, or bracket that is never closed is a syntax error
// at the item's line.
func stmtToksKo(it scan.Item, path string) ([]tokKo, error) {
	toks, ok := tokenizeKo(it.Text)
	if !ok {
		return nil, errAtKo(path, it.No, diag.CodeSyntax, "unclosed backtick, quote, brace, or bracket in %q", it.Text)
	}
	return toks, nil
}
