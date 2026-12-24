//ff:func feature=custom type=util control=sequence
//ff:what sortDiagnostics — 진단을 파일·줄·열·코드, 다음 메시지 순으로 안정 정렬한다
package custom

import (
	"cmp"
	"slices"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// sortDiagnostics orders diagnostics by diagnostic.Compare (file, line,
// column, code) and breaks ties by message, so output does not depend on
// processing order.
func sortDiagnostics(d []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	slices.SortStableFunc(d, func(a, b diagnostic.Diagnostic) int {
		return cmp.Or(diagnostic.Compare(a, b), cmp.Compare(a.Message, b.Message))
	})
	return d
}
