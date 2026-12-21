//ff:func feature=check type=util control=iteration dimension=1
//ff:what translationDestination — refuse existing trees and aliases into the input directory
package check

import (
	"fmt"
	"os"
	"path/filepath"
)

func translationDestination(path, out string) error {
	if out == "" {
		return fmt.Errorf("directory translation requires -o pointing to a new directory")
	}
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		return fmt.Errorf("output already exists or is inaccessible: %s", out)
	}
	root, err := os.Stat(path)
	if err != nil {
		return err
	}
	// Find the existing ancestor before creating anything. Resolve symlinks before
	// walking back up so aliases to a child of the source are caught as well.
	p, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	for {
		if _, err = os.Lstat(p); err == nil {
			break
		}
		if !os.IsNotExist(err) || p == filepath.Dir(p) {
			return err
		}
		p = filepath.Dir(p)
	}
	p, err = filepath.EvalSymlinks(p)
	if err != nil {
		return err
	}
	for {
		info, err := os.Stat(p)
		if err != nil {
			return err
		}
		if os.SameFile(info, root) {
			return fmt.Errorf("output must be outside input directory: %s", out)
		}
		if p == filepath.Dir(p) {
			return nil
		}
		p = filepath.Dir(p)
	}
}
