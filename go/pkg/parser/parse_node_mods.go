//ff:func feature=tango type=parser control=sequence
//ff:what parseNodeMods — parse a node's optional "with …" and "grounded on …" clauses after its checking target or role
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseNodeMods parses the optional modifier clauses of a node declaration
// that has no using clause — after "checking CASE_REF", or right after the
// role: [with_clause] [grounded_clause], the EN counterpart of the KO
// adnominal run (`기준으로 하는`, `근거로 하는`) that KO accepts on any node.
// Whether a modifier is allowed there is Validate's call (TGV-022 for `{…}`
// on a checking node, TGV-007 for a property a Rules entry already owns). It
// returns the unconsumed remainder.
func parseNodeMods(s string, path string, at textAt) (with []string, args []ast.DoArg, grounds []string, rest string, err error) {
	rest = strings.TrimSpace(s)
	if r, ok := takeKeyword(rest, "with"); ok {
		if with, args, rest, err = parseWithClause(r, path, at); err != nil {
			return nil, nil, nil, "", err
		}
		rest = strings.TrimSpace(rest)
	}
	if r, ok := takeKeyword(rest, "grounded"); ok {
		if grounds, rest, err = parseGroundedClause(r, path, at.line); err != nil {
			return nil, nil, nil, "", err
		}
	}
	return with, args, grounds, strings.TrimSpace(rest), nil
}
