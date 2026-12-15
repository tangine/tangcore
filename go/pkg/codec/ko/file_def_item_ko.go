//ff:func feature=tango type=parser control=selection
//ff:what fileDefItemKo — match a file definition '`x` 는 `loader` 을 "./x.json" 파일에서 읽는다' against fileDefPatKo
package ko

import (
	"strconv"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// fileDefItemKo matches a file definition against fileDefPatKo (toks and
// tokErr are the entry's tokenization; an unclosed delimiter is reported by
// defTokErrKo). The loader is a backtick name and the path one non-empty
// quoted string (TGP-018 otherwise — filePathMissKo); a file definition takes
// no child fields.
func fileDefItemKo(it scan.Item, toks []tokKo, tokErr error, path string) (ast.Definition, error) {
	if tokErr != nil {
		return ast.Definition{}, defTokErrKo(it, tokErr, path)
	}
	caps, ok := matchPatternKo(fileDefPatKo, toks)
	if !ok && filePathMissKo(toks) {
		return ast.Definition{}, errAtKo(path, it.No, diag.CodeDefinitionValue, "expected one non-empty quoted file path")
	}
	if !ok {
		return ast.Definition{}, errAtKo(path, it.No, diag.CodeSyntax, "expected '`이름` 은 `로더` 을 \"경로\" 파일에서 읽는다', got %q", it.Text)
	}
	file := ""
	if f := caps["file"]; len(f) > 0 {
		file, _ = strconv.Unquote(f[0].Text)
	}
	switch {
	case file == "":
		return ast.Definition{}, errAtKo(path, it.No, diag.CodeDefinitionValue, "expected one non-empty quoted file path")
	case len(it.Children) != 0:
		return ast.Definition{}, errAtKo(path, it.No, diag.CodeNoNestedItems, "file definition cannot have child fields")
	default:
		return defPosKo(ast.Definition{Name: caps["name"][0].Parts[0], Kind: ast.FileSpecDef, LoadType: caps["loader"][0].Parts[0], FilePath: file}, it, caps["name"][0]), nil
	}
}
