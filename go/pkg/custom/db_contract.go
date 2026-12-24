//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what dbContract — interface.yaml 하나를 읽어 DB 계약 표시마다(SQL 포트·canonical DDL/쿼리·DDL·SQL 문·postgres) 처음 맞은 곳에 TSV-013. 못 읽으면 TSP-001
package custom

import (
	"fmt"
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// dbContract reads the interface.yaml at p and reports TSV-013 once for
// every sign of dbContractSigns it shows, at the first match, in sign
// order. A file that cannot be read is TSP-001.
func dbContract(p string) []diagnostic.Diagnostic {
	src, err := os.ReadFile(p)
	if err != nil {
		return []diagnostic.Diagnostic{newDiagnostic(diagnostic.Pos{File: p}, CodeRead, err.Error())}
	}
	var diags []diagnostic.Diagnostic
	for _, sign := range dbContractSigns {
		loc := sign.re.FindIndex(src)
		if loc == nil {
			continue
		}
		at := offsetPos(p, src, loc[0])
		diags = append(diags, newDiagnostic(at, CodeDBContract, fmt.Sprintf("interface.yaml declares %s, making an injected store a database; %s", sign.reason, dbRoute)))
	}
	return diags
}
