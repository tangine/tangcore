//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what memberDiags — every document's references (TGV-032) and its single-document rules run knowing its package (validate.DiagnoseInPackage)
package registry

import (
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

// memberDiags returns, document by document of p, the TGV-032 of each
// referenced TANGO package that cannot be read (seePackageCases) and then the
// document's validation errors and lint warnings run as a member of p
// (validate.DiagnoseInPackage): its unqualified case references may name any
// case of p, and its alias-qualified references are judged by their kind.
func memberDiags(p *tangoPackage) diag.List {
	cases := packageCases(p)
	var out diag.List
	for _, d := range p.Docs {
		tango, unreadable := seePackageCases(d)
		out = append(out, unreadable...)
		out = append(out, validate.DiagnoseInPackage(d.AST, cases, tango)...)
	}
	return out
}
