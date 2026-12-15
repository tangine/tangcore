//ff:func feature=tango type=parser control=sequence
//ff:what blockToksKo — tokenize a statement that takes {…} blocks, an unclosed {…} reported as a malformed block (TGP-019)
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// blockToksKo tokenizes a statement whose form takes {…} blocks — a do
// statement (argument and output blocks) or a rule (rule arguments) — as
// stmtToksKo does, except that a {…} never closed is a malformed block
// (TGP-019, as the EN parser reports it), not a syntax error.
func blockToksKo(it scan.Item, path string) ([]tokKo, error) {
	toks, err := stmtToksKo(it, path)
	if err == nil {
		return toks, nil
	}
	if c, _ := unclosedOpenerKo(it.Text); c == '{' {
		return nil, errAtKo(path, it.No, diag.CodeArgBlock, "unclosed {…} block in %q", it.Text)
	}
	return nil, err
}
