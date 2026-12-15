//ff:func feature=tango type=validator control=iteration dimension=1 pattern=error-collection
//ff:what checkInternalIntervals — rejects an every interval that is neither a positive duration nor a clock time
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// checkInternalIntervals rejects every `every <interval>` trigger whose
// interval intervalProblem refuses. A time of day (`7:00`) passes here and is
// flagged by Lint as unsupported by gen. KO intervals arrive already
// normalized by the codec (`30초` → `30s`).
func checkInternalIntervals(doc *ast.Document) []error {
	var errs []error
	for _, in := range doc.Internals {
		if p := intervalProblem(in.Interval); in.Kind == ast.EveryTick && p != "" {
			errs = append(errs, errAt(doc.Path, internalAt(in), diag.CodeInterval, "tango:Internal: every interval %q %s", in.Interval, p))
		}
	}
	return errs
}
