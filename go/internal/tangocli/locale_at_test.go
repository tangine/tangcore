//ff:func feature=cli type=command control=iteration dimension=1
//ff:what localeAt — the code set of a check's diagnostics and where the first one with a given code starts
package tangocli

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// localeAt returns the sorted distinct codes of diags, space-joined, and
// where the first diagnostic with code starts: "line:col", or, for a tree
// check (tree true), "path:line:col" with the path relative to dir ("" when
// none has code).
func localeAt(diags diag.List, code, dir string, tree bool) (codes, at string) {
	set := map[string]bool{}
	for _, d := range diags {
		set[d.Code] = true
		if d.Code != code || at != "" {
			continue
		}
		at = fmt.Sprintf("%d:%d", d.Pos.Line, d.Pos.Col)
		if rel, err := filepath.Rel(dir, d.Path); tree && err == nil {
			at = filepath.ToSlash(rel) + ":" + at
		}
	}
	list := make([]string, 0, len(set))
	for c := range set {
		list = append(list, c)
	}
	sort.Strings(list)
	return strings.Join(list, " "), at
}
