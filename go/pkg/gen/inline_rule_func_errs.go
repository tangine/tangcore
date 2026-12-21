//ff:func feature=tangdown type=validator control=iteration dimension=1 pattern=error-collection
//ff:what inlineRuleFuncErrs — checks each tangdown:Rules entry's aliased using function: listed in Funcs, a rule, `{…}` names in its Usage
package gen

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// inlineRuleFuncErrs checks every tangdown:Rules entry whose using function is
// alias-qualified, like a case node's: the function must be listed in Funcs,
// be a rule, and accept the entry's `{…}` argument names as `in:` names.
func inlineRuleFuncErrs(doc *ast.Document, cache map[string]*funcsTable) diag.List {
	var errs diag.List
	for _, r := range doc.Rules {
		if r.Using == nil || r.Using.Alias == "" {
			continue
		}
		site := funcSite{At: ast.Span{Line: r.Line, Col: r.Col, EndLine: r.EndLine, EndCol: r.EndCol}, Label: "rule", Role: "a tangdown:Rules entry", Ref: r.Using, Want: funcKindRule, Args: r.Args}
		errs = append(errs, funcSiteErrs(doc.Path, site, lookupFuncsTable(doc, r.Using.Alias, cache))...)
	}
	return errs
}
