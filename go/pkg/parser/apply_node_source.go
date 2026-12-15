//ff:func feature=tango type=parser control=sequence
//ff:what applyNodeSource — parse a node's optional "using FUNC_REF ..." or "checking CASE_REF" source clause
package parser

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"regexp"
	"strings"
)

var quantifierEN = regexp.MustCompile("^for (all|any) `([^`]+)` in ctx\\[\"([^\"\\\\]+)\"\\]( |,|$)")

// applyNodeSource parses the optional predicate source of a node declaration —
// "using FUNC_REF [with_clause] [qual_clause] [grounded_clause]" (legacy
// migration input) or "checking CASE_REF" (verdict composition), the latter
// and a node without either followed by the optional with/grounded clauses
// (parseNodeMods) — onto n and returns the unconsumed remainder for the
// qualifier/level clauses.
func applyNodeSource(n *ast.Node, rest string, at textAt, path string) (string, error) {
	if using, ok := takeKeyword(rest, "using"); ok {
		ref, with, args, qual, grounds, tail, err := parseUsingClause(using, path, at)
		if err != nil {
			return "", err
		}
		n.Using, n.With, n.Args, n.Qualified, n.Grounds = &ref, with, args, qual, grounds
		return tail, nil
	}
	if checking, ok := takeKeyword(rest, "checking"); ok {
		ref, tail, err := parseCheckingClause(checking, path, at)
		if err != nil {
			return "", err
		}
		n.Checking, rest = &ref, tail
		if m := quantifierEN.FindStringSubmatch(strings.TrimSpace(tail)); m != nil {
			n.Quantifier = &ast.Iteration{Mode: m[1], Item: m[2], List: m[3], Line: n.Line}
			rest = strings.TrimSpace(tail)[len(m[0])-len(m[4]):]
		}
	}
	if n.Quantifier != nil && n.Quantifier.Item == "judgments" {
		return "", errAt(path, at.line, diag.CodeArgBlock, "judgments is read-only")
	}
	with, args, grounds, tail, err := parseNodeMods(rest, path, at)
	if err != nil {
		return "", err
	}
	n.With, n.Args, n.Grounds = with, args, grounds
	return tail, nil
}
