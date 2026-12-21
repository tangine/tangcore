//ff:func feature=tangdown type=parser control=sequence
//ff:what parseMarkdown — parses a TANGDOWN markdown document with the codec of its locale
package registry

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/codec/ko"
	"github.com/tangine/tangcore/go/pkg/parser"
)

// parseMarkdown parses the markdown text src of the document at path: with
// the Korean codec (ko.KoCodec.Encode) when the first section header is Korean
// (tangdownHeaderLocale), otherwise with the English parser
// (parser.ParseSource). A parse error is the parsers' diag.List (TGP codes,
// statement positions).
func parseMarkdown(path string, src []byte) (*ast.Document, error) {
	if tangdownHeaderLocale(src) != "ko" {
		return parser.ParseSource(string(src), path)
	}
	d, err := ko.KoCodec{}.Encode(src, path)
	if err != nil {
		return nil, err
	}
	return d.AST, nil
}
