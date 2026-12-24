//ff:func feature=check type=command control=iteration dimension=1
//ff:what locateDiags — fills the column of every line-only diagnostic from the source of its own document
package check

import "github.com/tangine/tangcore/go/pkg/diag"

// locateDiags returns l with each diagnostic located in the source of the
// document it names (diagSource, read once per path): a diagnostic with a
// line but no column gets its statement span (diag.List.Locate); the others
// keep their positions.
func locateDiags(l diag.List) diag.List {
	sources := make(map[string][]byte)
	out := make(diag.List, 0, len(l))
	for _, d := range l {
		src, ok := sources[d.File]
		if !ok {
			src = diagSource(d.File)
			sources[d.File] = src
		}
		out = append(out, diag.List{d}.Locate(src)...)
	}
	return out
}
