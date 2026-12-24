//ff:func feature=tangdown type=util control=sequence
//ff:what Save — serialize a Doc to a .geul file, written atomically
package tangeul

import (
	"fmt"
	"path/filepath"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
	"github.com/tangine/tangcore/go/pkg/tangeul/stream"
	"github.com/tangine/tangstd/go/pkg/atomicfile"
)

// Save serializes d with stream.WriteDoc and writes the bytes to path. The
// extension is fixed to .geul (README contract §5). The write is atomic
// (atomicfile.WriteFile): a reader never observes a partially written .geul
// file, and a failure before the final rename leaves path as it was and no
// temporary file. A new file is 0644; an existing one keeps its permission
// bits.
func Save(d *doc.Doc, path string) error {
	if filepath.Ext(path) != ".geul" {
		return fmt.Errorf("tangeul: Save expects a .geul file, got %q", path)
	}
	b, err := stream.WriteDoc(d)
	if err != nil {
		return err
	}
	return atomicfile.WriteFile(path, b, 0o644)
}
