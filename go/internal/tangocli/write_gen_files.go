//ff:func feature=cli type=command control=iteration dimension=1
//ff:what writeGenFiles — writes translatego's files under the output folder, mirroring their place under the input root
package tangocli

import (
	"os"
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/translatego"
)

// writeGenFiles writes each generated file under out at its path relative to
// root (a package directory root/a/b gives out/a/b), creating the folders.
// Only these files are written — an existing file of the same name is
// overwritten, every other file under out is left as it is.
func writeGenFiles(root, out string, files []translatego.File) error {
	for _, f := range files {
		rel, err := filepath.Rel(root, f.Path)
		if err != nil {
			return err
		}
		p := filepath.Join(out, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(f.Source), 0o644); err != nil {
			return err
		}
	}
	return nil
}
