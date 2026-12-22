//ff:func feature=tangdown type=validator control=iteration dimension=1 pattern=error-collection
//ff:what CheckFuncs — checks every alias-qualified call against the referenced package's Funcs registry
package gen

import "github.com/tangine/tangcore/go/pkg/ast"

// CheckFuncs reports every alias-qualified TANGDOWN call that the referenced Go
// package does not list in its Funcs registry. It checks tangdown:Rules entries
// and case nodes using an aliased function (the entry must be a rule and each
// `{…}` argument name an `in:` name of its Usage) and the do statements of
// provides and internal bodies (the entry must be a do, each argument name
// must be an `in:` name of its Usage — unless its `in:` is the wildcard "*"
// — and each output name an `out:` name).
// Packages are read statically from source. An alias whose package cannot be
// located or parsed, or whose Funcs is not a readable map literal, is one
// TGV-040 error at its See (funcsLoadErrs); its calls are not checked further.
// Unaliased (same-package) references are not checked, and nothing is checked
// when the document has no path or its directory does not exist on disk
// (docDirExists: a program-built AST, or one placed at a virtual path, has no
// module to locate packages from). The violations come
// back as a diag.List of TGV-033…037 and TGV-040 error diagnostics (nil when
// there are none), in document order: the See errors, then rules, case
// nodes, provides and internals.
func CheckFuncs(doc *ast.Document) error {
	return checkFuncs(doc, make(map[string]*funcsTable))
}

func checkFuncs(doc *ast.Document, cache map[string]*funcsTable) error {
	if !docDirExists(doc) {
		return nil
	}

	errs := inlineRuleFuncErrs(doc, cache)
	errs = append(errs, caseNodeFuncErrs(doc, cache)...)
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			if ref := n.Checking; ref != nil {
				errs = append(errs, externalTarget(doc, cache, ref.Alias, "case", ref.Name, ast.Span{Line: n.Line})...)
			}
		}
	}
	for _, s := range doc.Systems {
		errs = append(errs, execFuncErrs(doc, cache, s.Observations)...)
		errs = append(errs, execFuncErrs(doc, cache, s.Actions)...)
	}
	for _, ep := range doc.Provides {
		errs = append(errs, execFuncErrs(doc, cache, ep.Execs)...)
	}
	for _, in := range doc.Internals {
		errs = append(errs, execFuncErrs(doc, cache, in.Execs)...)
	}
	return append(funcsLoadErrs(doc, cache), errs...).Err()
}
