//ff:func feature=cli type=command control=iteration dimension=1
//ff:what locateDiags — fills the column of every line-only diagnostic from the source of its own document
package tangocli

import "github.com/toulminhq/tangocore/go/pkg/diag"

// locateDiags returns l with each diagnostic located in the source of the
// document it names (diagSource, read once per path): a diagnostic with a
// line but no column gets its statement span (diag.List.Locate); the others
// keep their positions.
func locateDiags(l diag.List) diag.List {
	sources := make(map[string][]byte)
	out := make(diag.List, 0, len(l))
	for _, d := range l {
		src, ok := sources[d.Path]
		if !ok {
			src = diagSource(d.Path)
			sources[d.Path] = src
		}
		out = append(out, diag.List{d}.Locate(src)...)
	}
	return out
}
