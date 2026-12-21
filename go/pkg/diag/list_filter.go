//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what List.Filter — the diagnostics of one severity, in order
package diag

// Filter returns the diagnostics of l whose severity is s, keeping their
// order; nil when there are none.
func (l List) Filter(s Severity) List {
	var out List
	for _, d := range l {
		if d.Severity == s {
			out = append(out, d)
		}
	}
	return out
}
