//ff:func feature=tangdown type=codegen control=iteration dimension=2
//ff:what collectMemoWrappers — maps every using function a case node registers to its memo wrapper name

//go:build ignore

package gen

import (
	"slices"
	"strconv"
)

// collectMemoWrappers returns the selector -> memo wrapper name map of every
// using function a case node registers (nodeUsing), one wrapper per distinct
// selector. Names come from memoWrapperName; when two selectors would get the
// same name (both spellings fold to one identifier), the later one in sorted
// selector order gets a numeric suffix, so the result is deterministic.
func collectMemoWrappers(gc *genContext) map[string]string {
	refs := map[string]string{}
	for _, c := range gc.Doc.Cases {
		for _, n := range c.Nodes {
			if ref := nodeUsing(gc, n); ref != nil {
				refs[refSelector(ref)] = memoWrapperName(ref)
			}
		}
	}
	selectors := make([]string, 0, len(refs))
	for sel := range refs {
		selectors = append(selectors, sel)
	}
	slices.Sort(selectors)
	taken := map[string]bool{}
	for _, sel := range selectors {
		name := refs[sel]
		for i := 2; taken[name]; i++ {
			name = refs[sel] + strconv.Itoa(i)
		}
		taken[name] = true
		refs[sel] = name
	}
	return refs
}
