//ff:func feature=tango type=parser control=selection
//ff:what parseDoArgKind — parse an argument value by its first byte: ctx["key"]["sub"], {…} object, […] array, or a JSON scalar (encoding/json)
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseDoArgKind parses the value of one do or rule argument (s starts at it): a ctx reference
// ctx["key"] or ctx["key"]["sub"] (parseCtxRef), a json-like object
// {name: value, …} (parseArgObject) or a json-like array [value, …]
// (parseArgArray), nested to any depth (depth limits are validate's job), or
// any JSON scalar — string, number, true/false, null — decoded by
// encoding/json (takeJSONScalar). It returns the argument without its Name, and the rest.
func parseDoArgKind(s string, at textAt, path string) (ast.DoArg, string, error) {
	switch {
	case strings.HasPrefix(s, "judgments["), strings.HasPrefix(s, `ctx["judgments"][`):
		tail, ok := strings.CutPrefix(s, "judgments")
		if !ok {
			tail = strings.TrimPrefix(s, `ctx["judgments"]`)
		}
		name, rest, valid := takeCtxIndex(tail)
		field := ""
		if valid && strings.HasPrefix(rest, "[") {
			field, rest, valid = takeCtxIndex(rest)
			valid = valid && (field == "verdict" || field == "results")
		}
		if !valid || name == "" || strings.HasPrefix(rest, "[") {
			return ast.DoArg{}, "", errAt(path, at.line, diag.CodeArgBlock, "invalid judgment reference %q", s)
		}
		return ast.DoArg{Kind: ast.CtxArg, Value: "judgments", Sub: name, Field: field}, rest, nil
	case strings.HasPrefix(s, "ctx["):
		key, sub, rest, err := parseCtxRef(s, at.line, path)
		return ast.DoArg{Kind: ast.CtxArg, Value: key, Sub: sub}, rest, err
	case strings.HasPrefix(s, "{"):
		items, rest, err := parseArgObject(s[1:], at, path)
		return ast.DoArg{Kind: ast.ObjectArg, Items: items}, rest, err
	case strings.HasPrefix(s, "["):
		items, rest, err := parseArgArray(s[1:], at, path)
		return ast.DoArg{Kind: ast.ArrayArg, Items: items}, rest, err
	default:
		return takeJSONScalar(s, at.line, path)
	}
}
