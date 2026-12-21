//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what buildMemoWrappers — renders one memo wrapper per using function, in name order

//go:build ignore

package gen

import (
	"slices"
	"strings"
)

// buildMemoWrappers renders the memo wrapper (renderMemoWrapper) of every
// entry of gc.Memo (selector -> wrapper name), ordered by wrapper name so the
// output is stable.
func buildMemoWrappers(w *strings.Builder, gc *genContext) {
	bySel := make(map[string]string, len(gc.Memo))
	names := make([]string, 0, len(gc.Memo))
	for sel, name := range gc.Memo {
		bySel[name] = sel
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		renderMemoWrapper(w, name, bySel[name])
	}
}
