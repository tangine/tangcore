//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what checkDoHTTPStatus — evaluate TSV-021 for each DoFunc, including named helpers.
package custom

import (
	"fmt"

	"github.com/tangine/tangcore/go/internal/check"
)

func (b *pkgBuilder) checkDoHTTPStatus(files []goFile) {
	edges := map[string][]string{}
	status := map[string]bool{}
	for _, f := range files {
		collectHTTPFacts(f, b.pkg.Path == tangstdModule+"/pkg/errors", edges, status)
	}
	for _, fn := range b.fnList {
		if fn.kind != KindDo {
			continue
		}
		facts := map[string]any{"function": b.pkg.Path + "." + fn.name, "httpStatus": reachesHTTPStatus(fn.name, edges, status, map[string]bool{})}
		if contract(check.CheckingDohttpstatus, facts) {
			b.diags = append(b.diags, newDiagnostic(fn.pos, CodeDoHTTPStatus, fmt.Sprintf("DoFunc %s chooses an HTTP error status; return facts or a status-free error and decide the response in TANGDOWN", fn.name)))
		}
	}
}
