//ff:func feature=tangdown type=codegen control=selection
//ff:what certaintyExpr — converts a certainty clause into a comparison of a verdict expression
package gen

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// certaintyExpr converts an "if <op> N% certain" clause into a comparison of
// the verdict expression v (a case verdict variable in a do body), using the
// spec's verdict/percent inverse: verdict = N/50 - 1.
func certaintyExpr(v string, c *ast.Certainty) string {
	threshold := formatFloat(float64(c.Percent)/50.0 - 1.0)
	switch c.Op {
	case "above":
		return fmt.Sprintf("%s > %s", v, threshold)
	case "less than":
		return fmt.Sprintf("%s < %s", v, threshold)
	case "at most":
		return fmt.Sprintf("%s <= %s", v, threshold)
	default: // "at least"
		return fmt.Sprintf("%s >= %s", v, threshold)
	}
}
