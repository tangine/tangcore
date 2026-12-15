//ff:func feature=cli type=command control=iteration dimension=1
//ff:what formatEffects — renders effect closure entries as a column-aligned table
package tangocli

import (
	"bytes"
	"fmt"
	"text/tabwriter"

	"github.com/toulminhq/tangocore/go/pkg/effects"
)

// formatEffects renders entries as a column-aligned table ("do", func,
// once, "(owner / condition)" — effectCond) matching the spec's effect
// summary example. An
// empty entries slice renders as an empty string.
func formatEffects(entries []effects.Entry) string {
	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 1, ' ', 0)
	for _, e := range entries {
		once := ""
		if e.Once {
			once = "once"
		}
		fmt.Fprintf(w, "do\t%s\t%s\t(%s / %s)\n", refString(e.Func), once, e.Owner, effectCond(e))
	}
	w.Flush()
	return buf.String()
}
