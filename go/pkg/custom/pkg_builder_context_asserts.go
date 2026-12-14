//ff:func feature=custom type=rule control=sequence
//ff:what pkgBuilder.contextAsserts — toulmin Context·Specs의 Get으로 받은 값을 comma-ok 없이 한 값으로 타입 단언하면 TSV-016
package custom

import (
	"fmt"
	"go/ast"
)

// contextAsserts reports a single-value type assertion v.(T) on a value
// v the function read with Get from one of its toulmin.Context or
// toulmin.Backing parameters (TSV-016, the old PRV-11 on
// ctx.Value("currentUser")): the value is any and the assertion panics
// when it has another type or is missing. The comma-ok form
// (x, ok := v.(T)), a type switch and toulmin.Arg are safe. Variables are
// matched by name within the function.
func (b *pkgBuilder) contextAsserts(f goFile, d *ast.FuncDecl, q qualifiers) {
	vals := getValues(d.Body, toulminParams(d, q))
	if len(vals) == 0 {
		return
	}
	safe := commaOkAsserts(d.Body)
	ast.Inspect(d.Body, func(n ast.Node) bool {
		ta, ok := n.(*ast.TypeAssertExpr)
		if !ok || ta.Type == nil || safe[ta] {
			return true
		}
		if x, ok := ta.X.(*ast.Ident); ok && vals[x.Name] {
			b.diags = append(b.diags, newDiagnostic(f.pos(ta.Pos()), CodeContextAssert, fmt.Sprintf("%s of %s asserts %s, read from Context or Backing, without comma-ok; write v, ok := %s.(T) and return an error when !ok, or use toulmin.Arg", d.Name.Name, b.pkg.Path, x.Name, x.Name)))
		}
		return true
	})
}
