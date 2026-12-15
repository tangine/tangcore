//ff:func feature=tango type=parser control=sequence
//ff:what parseStringListDefinitionKo — parse a JSON string-array 정의 body into a StringListDef
package ko

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func parseStringListDefinitionKo(name, source, path string, line int) (ast.Definition, bool, error) {
	if !strings.HasPrefix(strings.TrimSpace(source), "[") {
		return ast.Definition{}, false, nil
	}
	var values []string
	dec := json.NewDecoder(strings.NewReader(source))
	if err := dec.Decode(&values); err != nil {
		return ast.Definition{}, true, errAtKo(path, line, diag.CodeDefinitionValue, "invalid JSON string array: %v", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return ast.Definition{}, true, errAtKo(path, line, diag.CodeDefinitionValue, "unexpected value after JSON string array")
	}
	return ast.Definition{Name: name, Kind: ast.StringListDef, Strings: values, Line: line}, true, nil
}
