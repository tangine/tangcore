//ff:func feature=tango type=parser control=selection
//ff:what caseProperty — parse an unordered case header before the numbered body
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"regexp"
	"strconv"
	"strings"
)

var propertyPattern = regexp.MustCompile(`^(알파는 |지수는 )([0-9]+(?:\.[0-9]+)?|맥락\[.+\]) ?이다\.$`)

func caseProperty(c *ast.Case, text string, line, col int, path string, started bool) (int, error) {
	span := ast.Span{Line: line, Col: col, EndLine: line, EndCol: col + len(text)}
	fail := func(msg string) (int, error) { return 0, errAtKo(path, line, diag.CodeSyntax, "%s: %s", msg, text) }
	if started {
		return fail("case properties must precede the numbered body")
	}
	if m := retentionKO.FindStringSubmatch(text); m != nil {
		if c.Retention != nil {
			return fail("duplicate retention")
		}
		f, err := percentKO(m[1], line, path)
		if err != nil {
			return 0, err
		}
		c.Retention = &f
		return 8, nil
	}
	if text == "순환 가능하다." {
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
	if strings.HasPrefix(m[2], "맥락[") {
		key, sub, rest, err := parseCtxRefKo(m[2], line, path)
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
	if m[1] == "알파는 " {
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
