//ff:func feature=tango type=validator control=iteration dimension=2 pattern=error-collection
//ff:what caseNodeFuncErrs — checks each case node's aliased using function: listed in Funcs, a rule, `{…}` names in its Usage
package gen

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// caseNodeFuncErrs checks every case node whose using function is
// alias-qualified (a checking node names a case, not a function, and is
// skipped): the function must be listed in Funcs, be a rule, and accept the
// node's `{…}` argument names as `in:` names.
func caseNodeFuncErrs(doc *ast.Document, cache map[string]*funcsTable) diag.List {
	var errs diag.List
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			if n.Using == nil || n.Using.Alias == "" || n.Checking != nil {
				continue
			}
			site := funcSite{At: ast.Span{Line: n.Line, Col: n.Col, EndLine: n.EndLine, EndCol: n.EndCol}, Label: "rule", Role: "a case node", Ref: n.Using, Want: funcKindRule, Args: n.Args}
			errs = append(errs, funcSiteErrs(doc.Path, site, lookupFuncsTable(doc, n.Using.Alias, cache))...)
		}
	}
	return errs
}
