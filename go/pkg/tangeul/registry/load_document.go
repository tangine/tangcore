//ff:func feature=tango type=util control=sequence
//ff:what loadDocument — reads one TANGO document file, a .geul stream or a .md text, into its AST
package registry

import (
	"os"
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
)

// loadDocument reads the document at path: a .geul file through tangeul.Load
// (its tiling gate included), any other (a .md) by parsing its text
// (parseMarkdown). The AST's Path is path.
func loadDocument(path string) (*ast.Document, error) {
	if filepath.Ext(path) == ".geul" {
		d, err := tangeul.Load(path)
		if err != nil {
			return nil, err
		}
		return d.AST, nil
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseMarkdown(path, src)
}
