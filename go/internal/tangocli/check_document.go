//ff:func feature=cli type=command control=sequence
//ff:what checkDocument — the single-document check of one .md or .geul file, returning the document it read with its diagnostics
package tangocli

import (
	"fmt"
	"path/filepath"

	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
	"github.com/toulminhq/tangocore/go/pkg/validate"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// checkDocument checks the document file at path as a package of one
// document. A path that is neither .md nor .geul is an error. The document is
// read by registry.ReadDocument (a .md parsed in the locale of its headers, a
// .geul through tangeul.Load with its tiling verified); one that cannot be
// read gives its diagnostics (TGP, or TGV-032) and a nil document. A read
// document gives validate.Diagnose (TGV errors, then TGL warnings) and, when
// that holds no error, the gen.CheckFuncs diagnostics (funcsErrs) after them;
// the document is returned too, so tango gen generates the one it checked.
func checkDocument(path string) (*ast.Document, diag.List, error) {
	ctx := toulmin.NewContext()
	ctx.Set("extension", filepath.Ext(path))
	if score, _ := check.CheckingInvalidextension(ctx, nil); score > 0 {
		return nil, nil, fmt.Errorf("%s: not a TANGO document file; tango check md and tango gen take a .md, a .geul or a directory", path)
	}
	d, diags := registry.ReadDocument(path)
	if d == nil {
		return nil, diags, nil
	}
	diags = validate.Diagnose(d)
	return d, append(diags, funcsErrs(diags, []*ast.Document{d})...), nil
}
