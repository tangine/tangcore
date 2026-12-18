//ff:func feature=tango type=codegen control=sequence
//ff:what collectFlags — scans the Document once to decide optional imports/helpers needed
package gen

import (
	"slices"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// collectFlags scans the Document once to decide which optional imports
// and shared helper functions (tango runtime, time, tangoCaseVerdict) the
// generated file needs.
func collectFlags(doc *ast.Document) genFlags {
	return genFlags{Systems: len(doc.Systems) > 0,
		NeedsTango:      needsTango(doc),
		NeedsTime:       needsTime(doc),
		NeedsCaseHelper: needsCaseHelper(doc),
		NeedsCaseOptions: slices.ContainsFunc(doc.Cases, func(c ast.Case) bool {
			return c.Retention != nil || c.AllowCycles != nil || c.Alpha != 0 || c.N != 0 || c.AlphaRef != nil || c.NRef != nil
		}),
		DynamicOptions: slices.ContainsFunc(doc.Cases, func(c ast.Case) bool { return c.AlphaRef != nil || c.NRef != nil }),
		NeedsCaseTrace: slices.ContainsFunc(doc.Cases, caseHasLevel),
	}
}
