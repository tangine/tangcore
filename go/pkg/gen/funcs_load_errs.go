//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what funcsLoadErrs — one TGV-040 per See whose Go package's Funcs could not be read, at the See's path
package gen

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// funcsLoadErrs reports, in See order, every See alias that some call site
// looked up (cache) and whose package's Funcs could not be read (its table
// has a Problem): one TGV-040 error per alias, located at the See's package
// path (or the See statement when the path has no position). An alias
// declared twice is reported at its first See, the one gen resolves. An alias
// with no See is TGV-010's and is not reported here.
func funcsLoadErrs(doc *ast.Document, cache map[string]*funcsTable) diag.List {
	var errs diag.List
	done := map[string]bool{}
	for _, s := range doc.Sees {
		t := cache[s.Alias]
		if t == nil || t.Problem == "" || done[s.Alias] {
			continue
		}
		done[s.Alias] = true
		stmt := ast.Span{Line: s.Line, Col: s.Col, EndLine: s.EndLine, EndCol: s.EndCol}
		errs = append(errs, locatedErr(diag.CodeFuncsLoad, doc.Path, s.PackageSpan, stmt, "see `%s`: %s; the calls through it cannot be checked against Funcs", s.Alias, t.Problem))
	}
	return errs
}
