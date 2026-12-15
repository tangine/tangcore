//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what checkDuplicates — reports every repeated name in locs, keyed to its first occurrence
package validate

import "github.com/toulminhq/tangocore/go/pkg/diag"

// checkDuplicates walks locs in declaration order and reports every name seen
// more than once, referencing the line of its first declaration. kind labels
// the name space in the error message (e.g. "case name", "See alias"); scope,
// when non-empty, prefixes it (e.g. `case "c1": `). The "(first declared at
// line N)" tail is dropped when N is 0 (a .geul-loaded AST has no lines).
func checkDuplicates(path, scope, kind string, locs []nameLoc) []error {
	if !hasDuplicateNames(locs) {
		return nil
	}
	// Recover all duplicate locations in a single pass only on a violation.
	first := make(map[string]int)
	reported := make(map[string]bool)
	var errs []error
	for _, loc := range locs {
		line, ok := first[loc.Name]
		if !ok {
			first[loc.Name] = loc.At.Line
			continue
		}
		if reported[loc.Name] {
			continue
		}
		reported[loc.Name] = true
		errs = append(errs, errAt(path, loc.At, diag.CodeDuplicateName, "%sduplicate %s %q%s", scope, kind, loc.Name, firstDeclaredTail(line)))
	}
	return errs
}
