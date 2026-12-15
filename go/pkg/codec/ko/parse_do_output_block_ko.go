//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseDoOutputBlockKo — parse a do output block '{이름: 맥락["k"], …}' (one or more entries)
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// parseDoOutputBlockKo parses a do statement's output block at the start of s
// (which must start with '{'): one or more `name: 맥락["k"]` entries joined by
// commas, then '}'. The name is the function's output name (takeNameWordKo,
// kebab-case allowed); the value must be a ctx reference of one or two levels
// (parseCtxRefKo). It returns the entries in source order and the text after
// '}', each with the spans of its name and its 맥락 reference (end is the
// source column just past the text s is a suffix of, so a suffix r starts at
// end-len(r)). An empty block, a non-맥락 value, and a missing ':', ',' or '}' are
// errors; duplicate names or paths are left to validate.
func parseDoOutputBlockKo(s string, line, end int, path string) ([]ast.DoOutput, string, error) {
	rest := strings.TrimLeft(s, " \t")[1:]
	var outs []ast.DoOutput
	for {
		name, r, ok := takeNameWordKo(rest)
		nameEnd := end - len(r)
		r, colon := strings.CutPrefix(strings.TrimLeft(r, " \t"), ":")
		if !ok || !colon {
			return nil, "", errAtKo(path, line, diag.CodeArgBlock, "expected '이름:' in the do output block, got %q", rest)
		}
		if !strings.HasPrefix(strings.TrimLeft(r, " \t"), "맥락") {
			return nil, "", errAtKo(path, line, diag.CodeArgBlock, "do output %q: the value must be a 맥락[\"키\"] reference, got %q", name, r)
		}
		keyStart := end - len(strings.TrimLeft(r, " \t"))
		key, sub, r, err := parseCtxRefKo(r, line, path)
		if err != nil {
			return nil, "", err
		}
		if key == "judgments" {
			return nil, "", errAtKo(path, line, diag.CodeArgBlock, "judgments is read-only")
		}
		outs = append(outs, ast.DoOutput{Key: key, Sub: sub, Name: name,
			NameSpan: spanKo(line, nameEnd-len(name), nameEnd), KeySpan: spanKo(line, keyStart, end-len(r))})
		rest = strings.TrimLeft(r, " \t")
		if strings.HasPrefix(rest, "}") {
			return outs, rest[1:], nil
		}
		if rest, ok = strings.CutPrefix(rest, ","); !ok {
			return nil, "", errAtKo(path, line, diag.CodeArgBlock, "expected ',' or '}' in the do output block, got %q", rest)
		}
	}
}
