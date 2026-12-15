//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what localeCodes — test-only: the diagnostic codes `tango check md` reports for one source (parse TGP, else validate TGV/TGL), sorted
package ko

import (
	"sort"

	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

// localeCodes encodes src with c the way `tango check md` reads one file: a
// parse failure gives its TGP codes, otherwise the document's validate
// diagnostics (TGV errors and TGL warnings). The codes come back sorted and
// deduplicated, so two locales of one document compare as sets.
func localeCodes(c doc.Codec, src, path string) []string {
	var list diag.List
	d, err := c.Encode([]byte(src), path)
	if err != nil {
		list, _ = diag.FromError(err)
	} else {
		list = validate.Diagnose(d.AST)
	}
	seen := map[string]bool{}
	var out []string
	for _, x := range list {
		if !seen[x.Code] {
			seen[x.Code] = true
			out = append(out, x.Code)
		}
	}
	sort.Strings(out)
	return out
}
