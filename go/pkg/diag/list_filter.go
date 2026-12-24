//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what List.Filter — the diagnostics of one level, in order
package diag

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Filter returns the diagnostics of l whose level is level, keeping their
// order; nil when there are none.
func (l List) Filter(level diagnostic.Level) List {
	var out List
	for _, d := range l {
		if d.Level == level {
			out = append(out, d)
		}
	}
	return out
}
