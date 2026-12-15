//ff:func feature=tango type=parser control=selection
//ff:what defTokErrKo — the code of a 정의 entry whose delimiter is never closed, by the slot it opens
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// defTokErrKo reports a 정의 entry with a delimiter that is never closed
// (tokErr, stmtToksKo's error) by the slot it opens, as the EN parser reads
// the same text: a JSON list `[…` is a malformed definition value (TGP-018),
// so is an unclosed quote in a file definition (… 파일에서 읽는다, its path);
// an unclosed quote or a stray backtick in a 뜻한다 value breaks the literal
// rule (TGP-017); a backtick opening the entry (the term name) and anything
// else keep tokErr.
func defTokErrKo(it scan.Item, tokErr error, path string) error {
	c, off := unclosedOpenerKo(it.Text)
	file := strings.HasSuffix(strings.TrimSpace(it.Text), "읽는다")
	switch {
	case c == '[':
		return errAtKo(path, it.No, diag.CodeDefinitionValue, "invalid JSON string array: %q is never closed", it.Text[off:])
	case c == '"' && file:
		return errAtKo(path, it.No, diag.CodeDefinitionValue, "expected one non-empty quoted file path")
	case c == '"' || (c == '`' && off > 0 && !file):
		return errAtKo(path, it.No, diag.CodeLiteral, "unclosed quote or backtick in the literal of %q", it.Text)
	default:
		return tokErr
	}
}
