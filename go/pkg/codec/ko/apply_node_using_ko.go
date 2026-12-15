//ff:func feature=tango type=parser control=sequence
//ff:what applyNodeUsingKo — resolve a node's '<fn> 쓰는' clause to Using ref or (alias-qualified) Checking case
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// applyNodeUsingKo parses the clause before '쓰는' on a node declaration: either
// '`Y` 판정' / '`별칭`.`Y` 판정' (verdict composition → n.Checking, a CASE_REF with
// the same grammar as FUNC_REF) or a function reference
// '`fn`' / '`alias`.`fn`' (→ n.Using). It mirrors parser.applyNodeClause's
// using/checking split.
func applyNodeUsingKo(n *ast.Node, usingPart string, line int, path string) error {
	if before, ok := takeSuffixKo(usingPart, "판정"); ok {
		ref, rest, ok := parseRefKo(before)
		if !ok {
			return errAtKo(path, line, diag.CodeSyntax, "expected backtick-quoted case name before '판정'")
		}
		if strings.TrimSpace(skipParticlesKo(rest)) != "" {
			return errAtKo(path, line, diag.CodeTrailingText, "unexpected text before '판정': %q", before)
		}
		n.Checking = &ref
		return nil
	}
	ref, rest, ok := parseRefKo(usingPart)
	if !ok {
		return errAtKo(path, line, diag.CodeSyntax, "expected function reference before '쓰는', got %q", usingPart)
	}
	if strings.TrimSpace(skipParticlesKo(rest)) != "" {
		return errAtKo(path, line, diag.CodeTrailingText, "unexpected trailing text after function reference: %q", rest)
	}
	n.Using = &ref
	return nil
}
