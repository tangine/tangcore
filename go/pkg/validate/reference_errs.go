//ff:func feature=tango type=validator control=sequence pattern=error-collection
//ff:what referenceErrs — every dangling-reference violation the .geul stream cannot encode
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// referenceErrs runs the reference checks whose violations the .geul stream
// cannot even write (it has no slot for an undeclared node, case or alias):
// don't / supersedes nodes, exec trigger nodes, run / checking / endpoint /
// Internal case targets, and the checking / using / do / undo / do
// condition / Definitions Spec reference package aliases.
func referenceErrs(doc *ast.Document, pkgCases map[string]bool) []error {
	ctx := toulmin.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	var out []error
	actions["checkAttackRefs"] = func() error { out = append(out, checkAttackRefs(doc)...); return nil }
	actions["checkSupersedeRefs"] = func() error { out = append(out, checkSupersedeRefs(doc)...); return nil }
	actions["checkExecNodeRefs"] = func() error { out = append(out, checkExecNodeRefs(doc)...); return nil }
	actions["checkRunCaseRefs"] = func() error { out = append(out, checkRunCaseRefs(doc)...); return nil }
	actions["checkCheckingRefs"] = func() error { out = append(out, checkCheckingRefs(doc, pkgCases)...); return nil }
	actions["checkCheckingAliasRefs"] = func() error { out = append(out, checkCheckingAliasRefs(doc)...); return nil }
	actions["checkDoCondAliasRefs"] = func() error { out = append(out, checkDoCondAliasRefs(doc)...); return nil }
	actions["checkEndpointCaseRefs"] = func() error {
		out = append(out, checkSystems(doc, pkgCases)...)
		out = append(out, checkEndpointCaseRefs(doc, pkgCases)...)
		return nil
	}
	actions["checkInternalCaseRefs"] = func() error { out = append(out, checkInternalCaseRefs(doc, pkgCases)...); return nil }
	actions["checkUsingAliasRefs"] = func() error { out = append(out, checkUsingAliasRefs(doc)...); return nil }
	actions["checkSpecRefAliasRefs"] = func() error { out = append(out, checkSpecRefAliasRefs(doc)...); return nil }
	actions["checkExecFuncAliasRefs"] = func() error { out = append(out, checkExecFuncAliasRefs(doc)...); return nil }
	if err := check.ValidateReferences(ctx, nil); err != nil {
		panic(err)
	}
	return out
}
