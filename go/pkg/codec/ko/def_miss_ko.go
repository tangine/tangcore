//ff:func feature=tango type=parser control=sequence
//ff:what defMissKo — the error for a 정의 entry that matches no definition pattern
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// defMissKo reports a 정의 entry that matches defPatKo nowhere: without a
// leading backtick term name it is a syntax error; with one, it lacks the
// 뜻한다 keyword (outside names and strings) and is no definition.
func defMissKo(toks []tokKo, it scan.Item, path string) error {
	if len(toks) == 0 || toks[0].Kind != tkNameKo {
		return errAtKo(path, it.No, diag.CodeSyntax, "expected backtick-quoted term name, got %q", it.Text)
	}
	return errAtKo(path, it.No, diag.CodeUnknownStatement, "expected '뜻한다' in definition, got %q", it.Text)
}
