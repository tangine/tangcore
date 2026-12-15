//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseDoInto — parse a do edge's optional output clause 'into {name: ctx["key"], …}'
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseDoInto parses the optional output clause of a do edge: the keyword
// "into" followed by a json-like object {name: ctx["key"], name2:
// ctx["key"]["sub"], …} (parseArgObject) mapping each function output name to
// the ctx path it is written to, in source order. Without "into" it returns nil
// and rest unchanged. The removed form `into ctx["k"] as name`, a missing '{',
// an empty block, and a value that is not a ctx reference are errors; duplicate
// names/paths are left to validate.
func parseDoInto(rest string, at textAt, path string) ([]ast.DoOutput, string, error) {
	r, ok := takeKeyword(rest, "into")
	if !ok {
		return nil, rest, nil
	}
	r = trimStart(r)
	if strings.HasPrefix(r, "ctx[") {
		return nil, "", errAt(path, at.line, diag.CodeRemovedForm, "the output form 'into ctx[\"k\"] as name' is no longer accepted; write 'into {name: ctx[\"k\"]}'")
	}
	r, ok = strings.CutPrefix(r, "{")
	if !ok {
		return nil, "", errAt(path, at.line, diag.CodeArgBlock, "expected '{' after 'into' in do edge, got %q", r)
	}
	args, r, err := parseArgObject(r, at, path)
	if err != nil {
		return nil, "", err
	}
	if len(args) == 0 {
		return nil, "", errAt(path, at.line, diag.CodeArgBlock, "empty output block 'into {}' is not allowed")
	}
	outs := make([]ast.DoOutput, 0, len(args))
	for _, a := range args {
		if a.Kind != ast.CtxArg {
			return nil, "", errAt(path, at.line, diag.CodeArgBlock, "do output %q must be written to a ctx reference (ctx[\"key\"]), got a %s value", a.Name, a.Kind)
		}
		if a.Value == "judgments" {
			return nil, "", errAt(path, at.line, diag.CodeArgBlock, "judgments is read-only")
		}
		outs = append(outs, ast.DoOutput{Key: a.Value, Sub: a.Sub, Name: a.Name, NameSpan: a.NameSpan, KeySpan: a.ValueSpan})
	}
	return outs, r, nil
}
