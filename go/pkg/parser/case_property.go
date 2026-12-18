//ff:func feature=tango type=parser control=selection
//ff:what caseProperty — parse an unordered case header before the numbered body
package parser

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"regexp"
	"strconv"
	"strings"
)

var propertyPattern = regexp.MustCompile(`^(Alpha is |Exponent is )([0-9]+(?:\.[0-9]+)?|ctx\[.+\])\.$`)

func caseProperty(c *ast.Case, text string, line, col int, path string, started bool) (int, error) {
	span := ast.Span{Line: line, Col: col, EndLine: line, EndCol: col + len(text)}
	fail := func(msg string) (int, error) { return 0, errAt(path, line, diag.CodeSyntax, "%s: %s", msg, text) }
	if started {
		return fail("case properties must precede the numbered body")
	}
	if text == "Cycles are allowed." {
		if c.AllowCycles != nil {
			return fail("duplicate cycle declaration")
		}
		c.AllowCycles = &span
		return 5, nil
	}
	m := propertyPattern.FindStringSubmatch(text)
	if m == nil {
		return 0, nil
	}
	var v float64
	var ref *ast.DoArg
	if strings.HasPrefix(m[2], "ctx[") {
		key, sub, rest, err := parseCtxRef(m[2], line, path)
		if err != nil || rest != "" {
			return fail("expected a context reference")
		}
		ref = &ast.DoArg{Kind: ast.CtxArg, Value: key, Sub: sub}
	} else {
		var err error
		v, err = strconv.ParseFloat(m[2], 64)
		if err != nil || v <= 0 {
			return fail("expected a finite positive decimal")
		}
	}
	if m[1] == "Alpha is " {
		if c.Alpha != 0 || c.AlphaRef != nil {
			return fail("duplicate alpha")
		}
		c.Alpha, c.AlphaSpan, c.AlphaRef = v, span, ref
		return 6, nil
	}
	if c.N != 0 || c.NRef != nil {
		return fail("duplicate exponent")
	}
	c.N, c.NSpan, c.NRef = v, span, ref
	return 7, nil
}
