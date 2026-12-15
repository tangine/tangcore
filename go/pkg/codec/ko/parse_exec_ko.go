//ff:func feature=tango type=parser control=sequence
//ff:what parseExecKo — dispatch a case-body exec item by its sentence-final keyword
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// parseExecKo dispatches an execution edge by its SOV sentence-final keyword:
// 되돌린다 (undo — parseUndoExecKo), 진행한다 (run — parseRunExecKo), or the do
// statement (parseDoExecKo): 쓴다 (with an output block `해서 {이름: 맥락["k"], …} 에`;
// 에 may be attached to 쓴다) or 한다. 진행한다 is tried first, and 한다 matches only at a word
// boundary, so it never matches inside 진행한다 (nor the retired 실행한다, which is
// now an unrecognized statement). It returns ok=false (no error) when the item
// ends in none of these, so the caller can report an unrecognized case statement.
func parseExecKo(it scan.Item, path string) (ast.Exec, bool, error) {
	if body, ok := takeSuffixKo(it.Text, "되돌린다"); ok {
		ex, err := parseUndoExecKo(body, it.No, path)
		return ex, true, err
	}
	if body, ok := takeSuffixKo(it.Text, "진행한다"); ok {
		ex, err := parseRunExecKo(body, it.No, path)
		return ex, true, err
	}
	if body, ok := strings.CutSuffix(it.Text, "쓴다"); ok {
		ex, err := parseDoExecKo(body, true, it.No, path)
		return ex, true, err
	}
	if body, ok := takeSuffixKo(it.Text, "한다"); ok {
		ex, err := parseDoExecKo(body, false, it.No, path)
		return ex, true, err
	}
	return ast.Exec{}, false, nil
}
