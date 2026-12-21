//ff:func feature=check type=util control=sequence
//ff:what writeNewTranslation — never truncate an existing path
package check

import (
	"os"
	"path/filepath"
)

func writeNewTranslation(path string, text []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(text)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
