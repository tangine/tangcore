//ff:func feature=tango type=parser control=sequence
//ff:what parseConstValueKo — split a ConstDef's literal value from its ', 타입 <Ref>' tail
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseConstValueKo turns the value head "<값> 을" and the optional tail
// ", 타입 <Ref>" of a 뜻한다 definition into its literal value and an optional
// spec Ref. The trailing object particle is dropped — spaced, or flush when it is
// unambiguous (stripAttachedParticleKo) — and the value is read by parseLiteralKo:
// one matching pair of surrounding double quotes is syntax, and an unquoted value
// may not carry a separate Korean word.
func parseConstValueKo(valuePart, tail string, line int, path string) (string, *ast.Ref, error) {
	head := stripAttachedParticleKo(trimTrailingParticleKo(valuePart), "을", "를", true)
	if head == "" {
		return "", nil, errAtKo(path, line, diag.CodeSyntax, "expected a value before '뜻한다'")
	}
	value, err := parseLiteralKo(head, line, path)
	if err != nil {
		return "", nil, err
	}
	if tail == "" {
		return value, nil, nil
	}
	t := skipParticlesKo(tail)
	t, ok := takeKeywordKo(t, "타입")
	if !ok {
		return "", nil, errAtKo(path, line, diag.CodeSyntax, "expected '타입' in definition tail, got %q", tail)
	}
	ref, rest, ok := parseRefKo(strings.TrimSpace(t))
	if !ok {
		return "", nil, errAtKo(path, line, diag.CodeSyntax, "expected reference after '타입'")
	}
	if strings.TrimSpace(rest) != "" {
		return "", nil, errAtKo(path, line, diag.CodeTrailingText, "unexpected trailing text: %q", rest)
	}
	return value, &ref, nil
}
