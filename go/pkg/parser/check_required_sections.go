//ff:func feature=tangdown type=parser control=sequence
//ff:what checkRequiredSections — require Subject, one of Cases/Provides/Internal, and a case in a present Cases section
package parser

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

// checkRequiredSections reports a missing tangdown:Subject section and a document
// with none of tangdown:Cases, tangdown:Provides, tangdown:Internal (both at line 1),
// and a present Cases section without a concrete or abstract case (at its header).
// Cases itself is optional. It judges by section presence, not by parsed
// values, so a Subject whose item failed to parse is never misreported as
// missing.
func checkRequiredSections(doc *ast.Document, secs []section, path string) error {
	if _, ok := findSection(secs, "Subject"); !ok {
		return errAt(path, 1, diag.CodeRequiredSection, "tangdown:Subject section is required")
	}
	casesSec, hasCases := findSection(secs, "Cases")
	_, hasProvides := findSection(secs, "Provides")
	_, hasInternal := findSection(secs, "Internal")
	if !hasCases && !hasProvides && !hasInternal {
		return errAt(path, 1, diag.CodeRequiredSection, "at least one of tangdown:Cases, tangdown:Provides, tangdown:Internal sections is required")
	}
	if hasCases && len(doc.Cases) == 0 && len(doc.AbstractCases) == 0 {
		return errAt(path, casesSec.HeaderLine, diag.CodeRequiredSection, "tangdown:Cases requires at least one 'in case of `name`' or 'define the case of `name`' item")
	}
	return nil
}
