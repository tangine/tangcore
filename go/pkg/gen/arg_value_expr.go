//ff:func feature=tangdown type=codegen control=selection pattern=recursive
//ff:what argValueExpr — the Go value expression of an argument value (literal, bool, nil, tangine.CtxRef, map[string]any, []any)
package gen

import (
	"strconv"
	"strings"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// argValueExpr renders an argument value as a Go expression: a string literal
// as a quoted string, a number as int64(n) or float64(f) (numberGoExpr;
// checkDoSpecs/checkRuleArgs have already rejected a number with no Go value),
// true/false as is, null as nil, an object as map[string]any{"name": value,
// …} and an array as []any{value, …} in source order, and a ctx reference —
// at the top or at any depth inside an object or array — as
// tangine.CtxRef{Path: []string{"key"[, "sub"]}}, which tangine resolves
// against the current Context when the input is read (Backing.Get, Arg, OptArg;
// missing → nil). The expression holds no ctx value, so it can be built once.
func argValueExpr(a ast.DoArg) string {
	switch a.Kind {
	case ast.CtxArg:
		if a.Field != "" {
			return "tangine.CtxRef{Path: []string{" + strconv.Quote(a.Value) + ", " + strconv.Quote(a.Sub) + ", " + strconv.Quote(a.Field) + "}}"
		}
		return "tangine.CtxRef{Path: " + doSpecPath(a.Value, a.Sub) + "}"
	case ast.NumberArg:
		expr, _ := numberGoExpr(a.Value) // checkDoSpecs/checkRuleArgs reject an invalid number first
		return expr
	case ast.BoolArg:
		return a.Value
	case ast.NullArg:
		return "nil"
	case ast.ObjectArg:
		parts := make([]string, 0, len(a.Items))
		for _, it := range a.Items {
			parts = append(parts, strconv.Quote(it.Name)+": "+argValueExpr(it))
		}
		return "map[string]any{" + strings.Join(parts, ", ") + "}"
	case ast.ArrayArg:
		parts := make([]string, 0, len(a.Items))
		for _, it := range a.Items {
			parts = append(parts, argValueExpr(it))
		}
		return "[]any{" + strings.Join(parts, ", ") + "}"
	default:
		return strconv.Quote(a.Value)
	}
}
