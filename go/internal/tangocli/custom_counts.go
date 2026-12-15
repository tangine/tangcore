//ff:func feature=cli type=util control=iteration dimension=1
//ff:what customCounts — counts the check-level and lint-level diagnostics of pkg/custom
package tangocli

import "github.com/toulminhq/tangocore/go/pkg/custom"

// customCounts returns how many of diags are check-level and how many are
// lint-level.
func customCounts(diags []custom.Diagnostic) (checks, lints int) {
	for _, d := range diags {
		if d.Level == custom.LevelLint {
			lints++
			continue
		}
		checks++
	}
	return checks, lints
}
