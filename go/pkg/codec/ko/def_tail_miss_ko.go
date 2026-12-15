//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what defTailMissKo — the error for the tokens after 뜻한다 that are no ', 타입 <심볼>' tail
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// defTailMissKo reports tail, the tokens after a definition's 뜻한다 that do
// not match defTailPatKo, by the meaning of TGP-014/015 (trailOrMissKo): a
// whole ', 타입 <심볼>' tail followed by more tokens leaves those over
// (TGP-015); a tail that opens the type clause (the comma or 타입) but is
// broken is TGP-014; anything else is text left over after 뜻한다
// (TGP-015).
func defTailMissKo(tail []tokKo, it scan.Item, path string) error {
	for j := len(tail) - 1; j >= 1; j-- {
		if _, ok := matchPatternKo(defTailPatKo, tail[:j]); ok {
			return errAtKo(path, it.No, diag.CodeTrailingText, "unexpected trailing text: %q", tokensTextKo(tail[j:]))
		}
	}
	if tail[0].Kind == tkCommaKo || wordAtKo(tail, 0) == "타입" {
		return errAtKo(path, it.No, diag.CodeSyntax, "expected ', 타입 <심볼>' (a backtick reference) after '뜻한다', got %q", tokensTextKo(tail))
	}
	return errAtKo(path, it.No, diag.CodeTrailingText, "unexpected trailing text after '뜻한다': %q", tokensTextKo(tail))
}
