//ff:func feature=tangdown type=util control=sequence
//ff:what sortedEntryNames — returns a Funcs table's function names in sorted order
package gen

import (
	"maps"
	"slices"
)

// sortedEntryNames returns the keys of entries sorted, for deterministic messages.
func sortedEntryNames(entries map[string]funcsEntry) []string {
	return slices.Sorted(maps.Keys(entries))
}
