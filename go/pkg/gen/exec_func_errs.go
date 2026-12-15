//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what execFuncErrs — checks each aliased do statement against Funcs (kind do, in/out names)
package gen

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// execFuncErrs checks every alias-qualified do statement of one body: the
// function must be listed in Funcs, be a do, and accept the statement's
// argument and output names.
func execFuncErrs(doc *ast.Document, cache map[string]*funcsTable, execs []ast.Exec) diag.List {
	var errs diag.List
	for _, e := range execs {
		if e.Func == nil || e.Func.Alias == "" {
			continue
		}
		site := funcSite{At: ast.Span{Line: e.Line, Col: e.Col, EndLine: e.EndLine, EndCol: e.EndCol}, Label: "do", Role: "a do statement", Ref: e.Func, Want: funcKindDo, Args: e.Args, Outputs: e.Outputs}
		errs = append(errs, funcSiteErrs(doc.Path, site, lookupFuncsTable(doc, e.Func.Alias, cache))...)
	}
	return errs
}
