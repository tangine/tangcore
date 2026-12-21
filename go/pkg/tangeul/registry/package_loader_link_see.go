//ff:func feature=tangdown type=util control=sequence
//ff:what packageLoader.linkSee — resolves one See path by the filesystem; a TANGDOWN package is loaded, a reference back onto the active path is a load cycle
package registry

import (
	"path/filepath"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// linkSee resolves See s of document d of package p (if-else, one level).
// The path is taken relative to the document's directory and cleaned (`admin`,
// `./admin` and `../admin` all work) and its kind is decided by the
// filesystem (isTangdownPackageDir): a Go package is left out of d.Tangdown. A
// directory that exists but cannot be read is recorded as an unreadable
// package (TGV-032 at the See, reported by the package check). A package on
// the active reference path closes a load cycle (TGV-032 at this See,
// loadCycleDiag) and is linked without reading it again; any other TANGDOWN
// package is loaded (load) and linked under the alias.
func (l *packageLoader) linkSee(p *tangdownPackage, d *packageDoc, s ast.See) {
	dir, abs := filepath.Join(p.Dir, s.Package), filepath.Join(p.Abs, s.Package)
	_, isTangdown := l.files[abs]
	var err error
	if !isTangdown {
		isTangdown, err = isTangdownPackageDir(abs)
	}
	if !isTangdown {
		return
	}
	if err != nil {
		d.Tangdown[s.Alias] = &tangdownPackage{Dir: dir, Abs: abs, Err: err}
		return
	}
	if i := stackIndex(l.stack, abs); i >= 0 {
		l.cycles = append(l.cycles, loadCycleDiag(l.stack[i:], d, s))
		d.Tangdown[s.Alias] = l.stack[i]
		return
	}
	d.Tangdown[s.Alias] = l.load(dir, abs)
}
