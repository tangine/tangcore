//ff:func feature=check type=util control=iteration dimension=1
//ff:what customCounts — counts the check-level and lint-level diagnostics of pkg/custom
package check

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// customCounts returns how many of diags are check-level and how many are
// lint-level.
func customCounts(diags []diagnostic.Diagnostic) (checks, lints int) {
	for _, d := range diags {
		if d.Level == diagnostic.LevelLint {
			lints++
			continue
		}
		checks++
	}
	return checks, lints
}
