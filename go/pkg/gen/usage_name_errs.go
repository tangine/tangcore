//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what usageNameErrs — checks a call site's argument and output names against the entry's Usage
package gen

import (
	"slices"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// usageNameErrs reports each top-level argument name (a do argument or a
// rule's `{…}` argument) that is not an `in:` name and each output name that is
// not an `out:` name of e's Usage, in source order: arguments first, then
// outputs (TGV-036 for an argument, TGV-037 for an output). Names inside an object/array value are the function's own business
// and are not checked. A Usage whose `in:` is the wildcard "*" (toulmin's
// "any input name", e.g. response.JSON) takes any argument name, so only its
// output names are checked. Each points at the argument or output name
// when the parser located it, else at the statement.
func usageNameErrs(path, where string, site funcSite, e funcsEntry) diag.List {
	var errs diag.List
	anyIn := slices.Contains(e.In, "*")
	for _, a := range site.Args {
		if !anyIn && !slices.Contains(e.In, a.Name) {
			errs = append(errs, locatedErr(diag.CodeFuncInName, path, a.NameSpan, site.At, "%s: argument %q is not an in: name in the Usage of %q (allowed: %s)", where, a.Name, site.Ref.Name, allowedNames(e.In)))
		}
	}
	for _, o := range site.Outputs {
		if !slices.Contains(e.Out, o.Name) {
			errs = append(errs, locatedErr(diag.CodeFuncOutName, path, o.NameSpan, site.At, "%s: output %q is not an out: name in the Usage of %q (allowed: %s)", where, o.Name, site.Ref.Name, allowedNames(e.Out)))
		}
	}
	return errs
}
