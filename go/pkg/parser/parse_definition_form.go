//ff:func feature=tango type=parser control=sequence
//ff:what parseDefinitionForm — parse one Definitions entry (const or struct)
package parser

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// parseDefinitionForm parses "`x` means <literal> [as <Ref>]" (ConstDef) or
// "`x` means" followed by nested "has `f` as Type" children (StructDef).
func parseDefinitionForm(it item, path string) (ast.Definition, error) {
	name, rest, ok := takeBacktick(it.Text)
	if !ok {
		return ast.Definition{}, errAt(path, it.Line, diag.CodeSyntax, "expected backtick-quoted term name, got %q", it.Text)
	}
	if def, matched, err := parseFileDefinition(name, rest, path, it.Line); matched {
		if len(it.Children) != 0 && err == nil {
			return ast.Definition{}, errAt(path, it.Line, diag.CodeNoNestedItems, "file definition cannot have child fields")
		}
		return def, err
	}
	rest, ok = takeKeyword(rest, "means")
	if !ok {
		return ast.Definition{}, errAt(path, it.Line, diag.CodeSyntax, "expected 'means' after term name")
	}
	rest = strings.TrimSpace(rest)
	if rest == "" && len(it.Children) == 0 {
		return ast.Definition{}, errAt(path, it.Line, diag.CodeNestedItemsNeeded, "expected a value or nested 'has `field` as Type' items after 'means'")
	}
	if rest == "" {
		fields, err := parseDefinitionFields(it.Children, path)
		if err != nil {
			return ast.Definition{}, err
		}
		return ast.Definition{Name: name, Kind: ast.StructDef, Fields: fields, Line: it.Line}, nil
	}
	if def, matched, err := parseStringListDefinition(name, rest, path, it.Line); matched {
		if len(it.Children) != 0 && err == nil {
			return ast.Definition{}, errAt(path, it.Line, diag.CodeNoNestedItems, "string-list definition cannot have child fields")
		}
		return def, err
	}
	value, specRef, err := parseConstValue(rest, path, it.at())
	if err != nil {
		return ast.Definition{}, err
	}
	if err := rejectChildren(it, path); err != nil {
		return ast.Definition{}, err
	}
	return ast.Definition{Name: name, Kind: ast.ConstDef, Value: value, SpecRef: specRef, Line: it.Line}, nil
}
