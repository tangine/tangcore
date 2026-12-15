//ff:func feature=tango type=parser control=sequence
//ff:what parseStringListDefinition — parse a JSON string-array definition body into a StringListDef
package parser

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func parseStringListDefinition(name, source, path string, line int) (ast.Definition, bool, error) {
	if !strings.HasPrefix(strings.TrimSpace(source), "[") {
		return ast.Definition{}, false, nil
	}
	var values []string
	dec := json.NewDecoder(strings.NewReader(source))
	if err := dec.Decode(&values); err != nil {
		return ast.Definition{}, true, errAt(path, line, diag.CodeDefinitionValue, "invalid JSON string array: %v", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return ast.Definition{}, true, errAt(path, line, diag.CodeDefinitionValue, "unexpected value after JSON string array")
	}
	return ast.Definition{Name: name, Kind: ast.StringListDef, Strings: values, Line: line}, true, nil
}
