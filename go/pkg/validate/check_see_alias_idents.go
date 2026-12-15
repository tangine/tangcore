//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkSeeAliasIdents — every tango:See alias must become a usable Go import name (TGV-011)
package validate

import (
	"go/token"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkSeeAliasIdents reports a See alias whose Go import name (importName:
// the alias itself, or <alias>pkg for a Go keyword or predeclared identifier)
// is not a Go identifier, or is the blank identifier `_` — gen would emit a
// broken import (`계정 함수 "internal/account"`). A Hangul alias is fine: Go
// identifiers take Unicode letters. An empty alias is TGV-001's.
func checkSeeAliasIdents(doc *ast.Document) []error {
	var errs []error
	for _, s := range doc.Sees {
		name := importName(s.Alias)
		if s.Alias != "" && (!token.IsIdentifier(name) || name == "_") {
			errs = append(errs, errAt(doc.Path, orStmt(s.AliasSpan, seeAt(s)), diag.CodeAliasIdent,
				"See alias %q cannot be a Go import name: an alias is a Go identifier (letters, digits and _, not starting with a digit; no spaces or punctuation)", s.Alias))
		}
	}
	return errs
}
