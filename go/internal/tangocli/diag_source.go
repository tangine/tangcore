//ff:func feature=cli type=command control=sequence
//ff:what diagSource — the source text of the document a diagnostic names, nil when there is none
package tangocli

import (
	"os"
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/tangeul"
)

// diagSource returns the source text of the document at path, for
// diag.List.Locate (if-else, one level): a .geul's Source Text (tangeul.Load),
// any other file's bytes. It is nil when path cannot be read (a directory, a
// label such as "<cross-document>", a broken file); Locate then keeps the
// positions as they are.
func diagSource(path string) []byte {
	if filepath.Ext(path) == ".geul" {
		d, err := tangeul.Load(path)
		if err != nil {
			return nil
		}
		return d.Source
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return src
}
