//ff:func feature=tango type=util control=sequence
//ff:what buildSubject — set the document and package names from a Namespace node's two labels
package stream

import (
	"fmt"

	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// buildSubject reads the Subject from a Namespace node, whose labels are the
// document name then the package name (emitSubject's order). Any other label
// count is a hard error: a stream without the package name cannot be loaded.
func buildSubject(d *dec, tid toulmin.TID, labels map[toulmin.TID][]string) (doc.StmtRef, error) {
	ls := labels[tid]
	if len(ls) != 2 {
		return doc.StmtRef{}, fmt.Errorf("tangeul/stream: subject node needs a document and a package label, got %d labels", len(ls))
	}
	d.ast.Subject = ls[0]
	d.ast.Package = ls[1]
	return doc.StmtRef{Sec: toulmin.SectionSubject}, nil
}
