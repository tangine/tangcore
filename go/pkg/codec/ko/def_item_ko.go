//ff:func feature=tango type=parser control=selection
//ff:what defItemKo — match a 정의 entry (file, struct head, JSON string list, or constant) by pattern
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// defItemKo parses a 정의 entry. An entry ending in 읽는다 is a file definition
// (fileDefItemKo). Otherwise defPatKo locates the 뜻한다 keyword outside every
// name and string and the value before it is read verbatim: 다음(을) opens a
// struct whose fields are the children (and takes no tail), a leading '['
// is a JSON string list (no tail and no child fields either, as a file
// definition), anything else a constant with an
// optional ', 타입 <심볼>' tail (defSpecKo).
func defItemKo(it scan.Item, path string) (ast.Definition, error) {
	toks, err := stmtToksKo(it, path)
	if err != nil || lastWordKo(toks) == "읽는다" {
		return fileDefItemKo(it, toks, err, path)
	}
	caps, ok := matchPatternKo(defPatKo, toks)
	if !ok {
		return ast.Definition{}, defMissKo(toks, it, path)
	}
	name, v, tail := caps["name"][0].Parts[0], caps["value"], caps["tail"]
	head := trimTrailingParticleKo(it.Text[v[0].Off:v[len(v)-1].End])
	switch {
	case head == "다음" || head == "다음을" || head == "다음를":
		if len(tail) > 0 {
			return ast.Definition{}, errAtKo(path, it.No, diag.CodeTrailingText, "unexpected trailing text after '다음을 뜻한다': %q", tokensTextKo(tail))
		}
		fields, err := defFieldsKo(it.Children, path)
		return defPosKo(ast.Definition{Name: name, Kind: ast.StructDef, Fields: fields}, it, caps["name"][0]), err
	case v[0].Kind == tkListKo:
		if len(tail) > 0 {
			return ast.Definition{}, errAtKo(path, it.No, diag.CodeDefinitionValue, "unexpected value after JSON string array: %q", tokensTextKo(tail))
		}
		def, _, err := parseStringListDefinitionKo(name, stripAttachedParticleKo(head, "을", "를", false), path, it.No)
		if err == nil && len(it.Children) != 0 {
			return ast.Definition{}, errAtKo(path, it.No, diag.CodeNoNestedItems, "string-list definition cannot have child fields")
		}
		return defPosKo(def, it, caps["name"][0]), err
	}
	spec, err := defSpecKo(tail, it, path)
	if err != nil {
		return ast.Definition{}, err
	}
	value, _, err := parseConstValueKo(head, "", it.No, path)
	return defPosKo(ast.Definition{Name: name, Kind: ast.ConstDef, Value: value, SpecRef: spec}, it, caps["name"][0]), err
}
