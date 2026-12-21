//ff:func feature=tangdown type=validator control=iteration dimension=2 pattern=error-collection
//ff:what contextOrderDiags — TGV-041 for every endpoint and internal body of a package's documents
package registry

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/diag"
)

// contextOrderDiags runs the context read order check (bodyOrderDiags,
// TGV-041) on every endpoint body and internal body of the documents of p,
// with the host keys of opts (nil HostKeys: unknown, PackageOptions). There
// is no context key declaration in TANGDOWN: the do output that first writes a
// key declares it, and a body runs its steps in number order, so a read must
// come after that write (or a `required` line, or be a host key).
func contextOrderDiags(p *tangdownPackage, opts PackageOptions) diag.List {
	var host map[string]bool
	if opts.HostKeys != nil {
		host = make(map[string]bool, len(opts.HostKeys))
		for _, k := range opts.HostKeys {
			host[k] = true
		}
	}
	var out diag.List
	for _, d := range p.Docs {
		for _, ep := range d.AST.Provides {
			out = append(out, bodyOrderDiags(p, d, fmt.Sprintf("%q", ep.Name), bodySteps(ep.Requires, ep.Execs), host)...)
		}
		for _, in := range d.AST.Internals {
			out = append(out, bodyOrderDiags(p, d, internalLabel(in), bodySteps(nil, in.Execs), host)...)
		}
	}
	return out
}
