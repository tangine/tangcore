//ff:func feature=tangdown type=validator control=iteration dimension=1 pattern=error-collection
//ff:what execFuncErrs — checks each aliased do statement against Funcs (kind do, in/out names)
package gen

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// execFuncErrs checks every alias-qualified do statement of one body: the
// function must be listed in Funcs, be a do, and accept the statement's
// argument and output names.
func execFuncErrs(doc *ast.Document, cache map[string]*funcsTable, execs []ast.Exec) diag.List {
	var errs diag.List
	for _, e := range execs {
		at := ast.Span{Line: e.Line, Col: e.Col}
		errs = append(errs, externalTarget(doc, cache, e.SystemAlias, "system", e.System, at)...)
		errs = append(errs, externalTarget(doc, cache, e.NodeAlias, "case", e.Node, at)...)
		if e.Func == nil || e.Func.Alias == "" {
			continue
		}
		t := lookupFuncsTable(doc, e.Func.Alias, cache)
		if t.Exports["provides."+e.Func.Name] != "" {
			if len(e.Args)+len(e.Outputs) > 0 {
				errs = append(errs, diag.Errorf(diag.CodeFuncKind, doc.Path, e.Line, "external provided endpoint %q shares context and takes no bindings", e.Func.Name))
			}
			continue
		}
		site := funcSite{At: ast.Span{Line: e.Line, Col: e.Col, EndLine: e.EndLine, EndCol: e.EndCol}, Label: "do", Role: "a do statement", Ref: e.Func, Want: funcKindDo, Args: e.Args, Outputs: e.Outputs}
		errs = append(errs, funcSiteErrs(doc.Path, site, t)...)
	}
	return errs
}
