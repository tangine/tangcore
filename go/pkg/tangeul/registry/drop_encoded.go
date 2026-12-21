//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what dropEncoded — drops a .geul whose .md source sits beside it, so one document is not read twice
package registry

import (
	"path/filepath"
	"strings"
)

// dropEncoded returns names (document file names of one directory, in
// order) without every x.geul for which x.md is also listed: `tangdown encode
// x.md` writes x.geul beside its source, and the two are the same document,
// so the package reads the .md (the source the author edits) once instead of
// declaring every name twice.
func dropEncoded(names []string) []string {
	sources := make(map[string]bool)
	for _, n := range names {
		if filepath.Ext(n) == ".md" {
			sources[strings.TrimSuffix(n, ".md")] = true
		}
	}
	var out []string
	for _, n := range names {
		if filepath.Ext(n) == ".geul" && sources[strings.TrimSuffix(n, ".geul")] {
			continue
		}
		out = append(out, n)
	}
	return out
}
