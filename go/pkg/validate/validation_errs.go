//ff:func feature=tango type=validator control=sequence pattern=error-collection
//ff:what validationErrs — run every structural check on a Document and collect all violations
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// validationErrs runs every TGV rule of DIAGNOSTICS.ko.md on doc and collects
// every violation, in check order (pattern=error-collection).
func validationErrs(doc *ast.Document, pkgCases map[string]bool) []error {
	ctx := toulmin.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	var out []error
	actions["checkNameForms"] = func() error { out = append(out, checkNameForms(doc)...); return nil }
	actions["checkReservedFileName"] = func() error { out = append(out, checkReservedFileName(doc)...); return nil }
	actions["checkDuplicateCaseNames"] = func() error {
		out = append(out, checkDuplicateCaseNames(doc)...)
		out = append(out, checkAbstractCases(doc, pkgCases)...)
		return nil
	}
	actions["checkDuplicateNodeNames"] = func() error { out = append(out, checkDuplicateNodeNames(doc)...); return nil }
	actions["checkDuplicateSeeAlias"] = func() error { out = append(out, checkDuplicateSeeAlias(doc)...); return nil }
	actions["checkSeeAliasIdents"] = func() error { out = append(out, checkSeeAliasIdents(doc)...); return nil }
	actions["checkDuplicateDefNames"] = func() error { out = append(out, checkDuplicateDefNames(doc)...); return nil }
	actions["checkDefinitionKinds"] = func() error { out = append(out, checkDefinitionKinds(doc)...); return nil }
	actions["checkDuplicateRuleNames"] = func() error { out = append(out, checkDuplicateRuleNames(doc)...); return nil }
	actions["checkRuleBindings"] = func() error { out = append(out, checkRuleBindings(doc)...); return nil }
	actions["checkDuplicateEndpointNames"] = func() error { out = append(out, checkDuplicateEndpointNames(doc)...); return nil }
	actions["referenceErrs"] = func() error { out = append(out, referenceErrs(doc, pkgCases)...); return nil }
	actions["checkInternalIntervals"] = func() error { out = append(out, checkInternalIntervals(doc)...); return nil }
	actions["checkWithRefs"] = func() error { out = append(out, checkWithRefs(doc)...); return nil }
	actions["checkWeights"] = func() error { out = append(out, checkWeights(doc)...); return nil }
	actions["checkCaseExecs"] = func() error { out = append(out, checkCaseExecs(doc)...); return nil }
	actions["checkEndpointExecs"] = func() error { out = append(out, checkEndpointExecs(doc)...); return nil }
	actions["checkUndoRequiresDo"] = func() error { out = append(out, checkUndoRequiresDo(doc)...); return nil }
	actions["checkDoArgs"] = func() error { out = append(out, checkDoArgs(doc)...); return nil }
	actions["checkRuleArgs"] = func() error { out = append(out, checkRuleArgs(doc)...); return nil }
	actions["checkSingleRunPerNode"] = func() error { out = append(out, checkSingleRunPerNode(doc)...); return nil }
	actions["checkGoIdents"] = func() error { out = append(out, checkGoIdents(doc, pkgCases)...); return nil }
	actions["checkCheckingCycle"] = func() error { out = append(out, checkCheckingCycle(doc)...); return nil }
	actions["checkRunCycle"] = func() error { out = append(out, checkRunCycle(doc)...); return nil }
	actions["checkAttackCycle"] = func() error { out = append(out, checkAttackCycle(doc)...); return nil }
	actions["checkSupersedeCycle"] = func() error { out = append(out, checkSupersedeCycle(doc)...); return nil }
	if err := check.ValidateDocument(ctx, nil); err != nil {
		panic(err)
	}
	return out
}
