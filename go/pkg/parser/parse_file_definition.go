//ff:func feature=tango type=parser control=sequence
//ff:what parseFileDefinition — parse a file-backed definition ("reads `Type` from \"path\"")
package parser

import (
	"strconv"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseFileDefinition parses rest after a term name as a file definition
// (reads `Type` from "path"); ok is false when rest does not start with
// 'reads'. The path is one non-empty quoted string (TGP-018 otherwise — a
// second string among them); other text after it is left over (TGP-015).
func parseFileDefinition(name, rest, path string, line int) (ast.Definition, bool, error) {
	if !strings.HasPrefix(strings.TrimSpace(rest), "reads ") {
		return ast.Definition{}, false, nil
	}
	rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest), "reads"))
	typeName, rest, ok := takeBacktick(rest)
	if !ok || typeName == "" {
		return ast.Definition{}, true, errAt(path, line, diag.CodeSyntax, "expected backtick-quoted loader type after 'reads'")
	}
	rest, ok = takeKeyword(rest, "from")
	if !ok {
		return ast.Definition{}, true, errAt(path, line, diag.CodeSyntax, "expected 'from' after loader type")
	}
	rest = strings.TrimSpace(rest)
	quoted, err := strconv.QuotedPrefix(rest)
	tail := strings.TrimSpace(strings.TrimPrefix(rest, quoted))
	if err != nil || quoted == `""` || strings.HasPrefix(tail, `"`) {
		return ast.Definition{}, true, errAt(path, line, diag.CodeDefinitionValue, "expected one non-empty quoted file path")
	}
	if tail != "" {
		return ast.Definition{}, true, errAt(path, line, diag.CodeTrailingText, "unexpected trailing text: %q", tail)
	}
	filePath, _ := strconv.Unquote(quoted)
	return ast.Definition{Name: name, Kind: ast.FileSpecDef, LoadType: typeName, FilePath: filePath, Line: line}, true, nil
}
