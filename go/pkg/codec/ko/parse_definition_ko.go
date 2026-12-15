//ff:func feature=tango type=parser control=sequence
//ff:what parseDefinitionKo — parse one 정의 entry (const value or struct head)
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/diag"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// parseDefinitionKo parses a tango:정의 entry. 뜻한다 sits mid-statement (a
// ', 타입 <Ref>' tail may follow), so it is located by contains-keyword dispatch.
// "다음(을) 뜻한다" — with the particle spaced, attached, or omitted — opens a
// StructDef whose fields are the item's children; otherwise the head is a JSON
// string list or a ConstDef literal with an optional 타입 spec Ref. The object
// particle is only ever peeled as a whole token or by stripAttachedParticleKo,
// so `마을 뜻한다` keeps the value 마을.
func parseDefinitionKo(it scan.Item, path string) (ast.Definition, error) {
	name, rest, ok := takeBacktick(it.Text)
	if !ok {
		return ast.Definition{}, errAtKo(path, it.No, diag.CodeSyntax, "expected backtick-quoted term name, got %q", it.Text)
	}
	rest = skipParticlesKo(rest)
	if def, matched, err := parseFileDefinitionKo(name, rest, path, it.No); matched {
		if len(it.Children) != 0 && err == nil {
			return ast.Definition{}, errAtKo(path, it.No, diag.CodeNoNestedItems, "file definition cannot have child fields")
		}
		return def, err
	}
	idx := indexOutsideQuotesKo(rest, "뜻한다")
	if idx < 0 {
		return ast.Definition{}, errAtKo(path, it.No, diag.CodeUnknownStatement, "expected '뜻한다' in definition, got %q", it.Text)
	}
	valuePart := strings.TrimSpace(rest[:idx])
	tail := strings.TrimSpace(rest[idx+len("뜻한다"):])
	if head := trimTrailingParticleKo(valuePart); head == "다음" || head == "다음을" || head == "다음를" {
		if tail != "" {
			return ast.Definition{}, errAtKo(path, it.No, diag.CodeTrailingText, "unexpected trailing text after '다음을 뜻한다': %q", tail)
		}
		fields, err := parseDefinitionFieldsKo(it.Children, path)
		if err != nil {
			return ast.Definition{}, err
		}
		return ast.Definition{Name: name, Kind: ast.StructDef, Fields: fields, Line: it.No}, nil
	}
	listPart := stripAttachedParticleKo(trimTrailingParticleKo(valuePart), "을", "를", false)
	if def, matched, err := parseStringListDefinitionKo(name, listPart, path, it.No); matched {
		return def, err
	}
	value, specRef, err := parseConstValueKo(valuePart, tail, it.No, path)
	if err != nil {
		return ast.Definition{}, err
	}
	return ast.Definition{Name: name, Kind: ast.ConstDef, Value: value, SpecRef: specRef, Line: it.No}, nil
}
