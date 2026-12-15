//ff:func feature=cli type=command control=sequence
//ff:what checkLocaleSide — check one edition of a localePair under a directory and return its diagnostics
package tangocli

import (
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

// checkLocaleSide writes one edition of r under dir and checks it as the row
// says: a tree with checkDir(dir); a noPath document read by
// registry.ReadDocument and checked by validate.Diagnose with its path
// cleared; any other document with checkFile. Unless the edition brings its
// own module (a go.mod in tree), dir is a workspace of localeStubs
// (writeFuncsStubs), so the Funcs check locates app/f and app/g.
func checkLocaleSide(t *testing.T, dir string, r localePair, src string, tree map[string]string) diag.List {
	t.Helper()
	if tree["go.mod"] == "" {
		writeFuncsStubs(t, dir, localeStubs)
	}
	if tree != nil {
		for name, s := range tree {
			writeCheckFile(t, filepath.Join(dir, name), s)
		}
		return checkDir(dir)
	}
	file := r.file
	if file == "" {
		file = "d.md"
	}
	p := filepath.Join(dir, file)
	writeCheckFile(t, p, src)
	if r.noPath {
		d, diags := registry.ReadDocument(p)
		if d == nil {
			return diags
		}
		d.Path = ""
		return validate.Diagnose(d)
	}
	diags, err := checkFile(p)
	if err != nil {
		t.Fatalf("%s %s: %v", r.code, r.sub, err)
	}
	return diags
}
