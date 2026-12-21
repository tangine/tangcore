//ff:func feature=tangdown type=util control=sequence pattern=error-collection
//ff:what sortErrsByLine — orders collected violations by source line, keeping check order within a line
package validate

import "sort"

// sortErrsByLine stably orders errs by their "path:line:" line so an author
// reads the violations top to bottom; violations on the same line (or with
// no line) keep the order the checks produced them in.
func sortErrsByLine(path string, errs []error) []error {
	sort.SliceStable(errs, func(i, j int) bool { return errLine(path, errs[i]) < errLine(path, errs[j]) })
	return errs
}
