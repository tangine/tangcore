//ff:func feature=tangdown type=parser control=selection
//ff:what formMissKo — the error for a statement that matches no pattern of its form (TGP-013 without the final keyword, else TGP-014)
package ko

import "github.com/tangine/tangcore/go/pkg/diag"

// formMissKo reports a statement that matched no pattern of the one form its
// section allows (canon is the canonical form, final its sentence-final
// keyword): without that keyword the item is no statement of the section
// (TGP-013); with it, an element is missing or misplaced (TGP-014).
func formMissKo(toks []tokKo, final, canon string, line int, path string) error {
	switch {
	case lastWordKo(toks) != final:
		return errAtKo(path, line, diag.CodeUnknownStatement, "expected '%s', got %q", canon, tokensTextKo(toks))
	default:
		return errAtKo(path, line, diag.CodeSyntax, "expected '%s', got %q", canon, tokensTextKo(toks))
	}
}
