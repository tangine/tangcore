//ff:func feature=tangdown type=parser control=sequence
//ff:what checkItemNames — reject an item whose backtick-quoted names are ill-formed
package parser

import "github.com/tangine/tangcore/go/pkg/diag"

// checkItemNames reports the first ill-formed backtick-quoted name in a
// non-struck item (struck items are comments and are not checked). An empty
// name (“), surrounding or doubled spaces, control characters or invalid
// UTF-8 would otherwise flow into the AST and the .geul stream unnoticed.
func checkItemNames(it item, path string) error {
	if it.Struck {
		return nil
	}
	if name, reason, bad := firstBadName(it.Text); bad {
		return errAt(path, it.Line, diag.CodeNameForm, "invalid name %q: %s", name, reason)
	}
	return nil
}
