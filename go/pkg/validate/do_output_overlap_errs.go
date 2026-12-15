//ff:func feature=tango type=validator control=iteration dimension=1
//ff:what doOutputOverlapErrs — one do must not write both ctx["k"] and a path under it, ctx["k"]["s"] (TGV-021)
package validate

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// doOutputOverlapErrs reports every output of one do statement whose ctx path
// overlaps an earlier output's: a whole key ctx["k"] together with a
// second-level path ctx["k"]["s"] under it, in either order — the writes
// would overwrite each other. Equal paths are doOutputErrs' (written twice);
// an empty key is not compared. Each points at the later output's ctx
// reference when the parser located it, else at the statement stmt.
func doOutputOverlapErrs(path, owner string, stmt ast.Span, outs []ast.DoOutput) []error {
	var errs []error
	whole := make(map[string]bool)
	sub := make(map[string]string)
	for _, o := range outs {
		switch {
		case o.Key == "":
		case o.Sub == "" && sub[o.Key] != "":
			errs = append(errs, errAt(path, orStmt(o.KeySpan, stmt), diag.CodeOutput, "%s: do outputs write ctx[%q] and ctx[%q][%q], which overlap", owner, o.Key, o.Key, sub[o.Key]))
		case o.Sub != "" && whole[o.Key]:
			errs = append(errs, errAt(path, orStmt(o.KeySpan, stmt), diag.CodeOutput, "%s: do outputs write ctx[%q] and ctx[%q][%q], which overlap", owner, o.Key, o.Key, o.Sub))
		}
		if o.Sub == "" {
			whole[o.Key] = true
		} else if sub[o.Key] == "" {
			sub[o.Key] = o.Sub
		}
	}
	return errs
}
