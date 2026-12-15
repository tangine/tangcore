//ff:func feature=tango type=parser control=sequence
//ff:what fieldItemKo — match a struct field '`f` 를 가진다, 타입 T' against fieldPatKo
package ko

import (
	"strings"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// fieldItemKo matches a struct definition's field against fieldPatKo; the
// type is a built-in type word or a backtick reference ("alias.Name").
func fieldItemKo(it scan.Item, path string) (ast.Field, error) {
	toks, err := stmtToksKo(it, path)
	if err != nil {
		return ast.Field{}, err
	}
	caps, ok := matchPatternKo(fieldPatKo, toks)
	if !ok && !hasWordKo(toks, "가진다") {
		return ast.Field{}, errAtKo(path, it.No, diag.CodeUnknownStatement, "expected '`필드` 를 가진다, 타입 T', got %q", it.Text)
	}
	if !ok {
		return ast.Field{}, errAtKo(path, it.No, diag.CodeSyntax, "expected '`필드` 를 가진다, 타입 T', got %q", it.Text)
	}
	typ := caps["type"][0]
	f := ast.Field{Name: caps["name"][0].Parts[0], Type: typ.Text, NameSpan: tokSpanKo(it, caps["name"][0])}
	f.Line, f.Col, f.EndLine, f.EndCol = stmtPosKo(it)
	if typ.Kind == tkNameKo {
		f.Type = strings.Join(typ.Parts, ".")
	}
	return f, nil
}
