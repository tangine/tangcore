//ff:func feature=tango type=util control=sequence
//ff:what Save — serialize a Doc to a .geul file with an atomic temp+rename write
package tangeul

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/stream"
)

// Save serializes d with stream.WriteDoc and writes the bytes to path. The
// extension is fixed to .geul (README contract §5). The write is atomic: bytes
// go to a temporary file in the destination directory and are then renamed over
// path, so a reader never observes a partially written .geul file. The temp
// file is always closed after the write (a write and a close error are joined)
// and is removed on any failure before the rename. The temp file is created
// 0600, so it is set to 0644 (an ordinary readable file) before the rename.
func Save(d *doc.Doc, path string) error {
	if filepath.Ext(path) != ".geul" {
		return fmt.Errorf("tangeul: Save expects a .geul file, got %q", path)
	}
	b, err := stream.WriteDoc(d)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".geul-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	_, writeErr := tmp.Write(b)
	err = errors.Join(writeErr, tmp.Close())
	if err == nil {
		err = os.Chmod(tmpName, 0o644)
	}
	if err == nil {
		err = os.Rename(tmpName, path)
	}
	if err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}
