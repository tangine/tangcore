//ff:func feature=tangdown type=codegen control=sequence
//ff:what numberGoExpr — the Go expression of a JSON number argument: int64(n) for an integer, float64(f) otherwise
package gen

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// numberGoExpr converts the text of a number argument into a Go expression:
// an integer (no '.', 'e' or 'E') must fit int64 and becomes int64(n), any
// other number must parse as a finite float64 and becomes float64(f). Both are
// written in Go's canonical form, so a JSON text Go would read differently
// (e.g. a leading zero) cannot slip through. A text that is neither is an
// error (validate reports JSON-grammar violations first).
func numberGoExpr(v string) (string, error) {
	if !strings.ContainsAny(v, ".eE") {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return "", fmt.Errorf("number %s does not fit int64", v)
		}
		return "int64(" + strconv.FormatInt(n, 10) + ")", nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsInf(f, 0) {
		return "", fmt.Errorf("number %s is not a finite float64", v)
	}
	return "float64(" + strconv.FormatFloat(f, 'g', -1, 64) + ")", nil
}
