//ff:func feature=tango type=validator control=sequence pattern=error-collection
//ff:what validationErrs — run every structural check on a Document and collect all violations
package validate

import "github.com/toulminhq/tango/go/pkg/ast"

// validationErrs runs every TGV rule of DIAGNOSTICS.ko.md on doc and collects
// every violation, in check order (pattern=error-collection).
func validationErrs(doc *ast.Document, pkgCases map[string]bool) []error {
	errs := checkNameForms(doc)
	errs = append(errs, checkReservedFileName(doc)...)
	errs = append(errs, checkDuplicateCaseNames(doc)...)
	errs = append(errs, checkDuplicateNodeNames(doc)...)
	errs = append(errs, checkDuplicateSeeAlias(doc)...)
	errs = append(errs, checkSeeAliasIdents(doc)...)
	errs = append(errs, checkDuplicateDefNames(doc)...)
	errs = append(errs, checkDefinitionKinds(doc)...)
	errs = append(errs, checkDuplicateRuleNames(doc)...)
	errs = append(errs, checkRuleBindings(doc)...)
	errs = append(errs, checkDuplicateEndpointNames(doc)...)
	errs = append(errs, referenceErrs(doc, pkgCases)...)
	errs = append(errs, checkInternalIntervals(doc)...)
	errs = append(errs, checkWithRefs(doc)...)
	errs = append(errs, checkWeights(doc)...)
	errs = append(errs, checkCaseExecs(doc)...)
	errs = append(errs, checkEndpointExecs(doc)...)
	errs = append(errs, checkUndoRequiresDo(doc)...)
	errs = append(errs, checkDoArgs(doc)...)
	errs = append(errs, checkRuleArgs(doc)...)
	errs = append(errs, checkSingleRunPerNode(doc)...)
	errs = append(errs, checkGoIdents(doc, pkgCases)...)
	errs = append(errs, checkCheckingCycle(doc)...)
	errs = append(errs, checkRunCycle(doc)...)
	errs = append(errs, checkAttackCycle(doc)...)
	errs = append(errs, checkSupersedeCycle(doc)...)
	return errs
}
