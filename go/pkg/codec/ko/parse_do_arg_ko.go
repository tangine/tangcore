//ff:func feature=tango type=parser control=sequence
//ff:what parseDoArgKo — parse one named argument 'name: value' (a do/rule argument or a nested object field)
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseDoArgKo parses one named argument (a do or rule argument, or a nested
// object field) at the start of s: an unquoted name
// (takeNameWordKo), ':', and a value (parseDoArgValueKo). It returns the
// argument, with the span of its name (end positions it as in
// parseArgObjectKo), and the text after its value.
func parseDoArgKo(s string, line, end int, path string) (ast.DoArg, string, error) {
	name, rest, ok := takeNameWordKo(s)
	nameEnd := end - len(rest)
	if !ok {
		return ast.DoArg{}, "", errAtKo(path, line, diag.CodeArgBlock, "expected argument name in arguments: %q", s)
	}
	rest, ok = strings.CutPrefix(strings.TrimLeft(rest, " \t"), ":")
	if !ok {
		return ast.DoArg{}, "", errAtKo(path, line, diag.CodeArgBlock, "expected ':' after argument name %q", name)
	}
	a, rest, err := parseDoArgValueKo(rest, line, end, path)
	if err != nil {
		return ast.DoArg{}, "", err
	}
	a.Name, a.NameSpan = name, spanKo(line, nameEnd-len(name), nameEnd)
	return a, rest, nil
}
