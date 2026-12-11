//ff:func feature=custom type=util control=sequence
//ff:what sortDiagnostics — 진단을 파일·줄·열·코드, 다음 메시지 순으로 안정 정렬한다
package custom

import (
	"cmp"
	"slices"
)

// sortDiagnostics orders diagnostics by Compare (file, line,
// column, code) and breaks ties by message, so output does not depend on
// processing order.
func sortDiagnostics(d []Diagnostic) []Diagnostic {
	slices.SortStableFunc(d, func(a, b Diagnostic) int {
		return cmp.Or(Compare(a, b), cmp.Compare(a.Message, b.Message))
	})
	return d
}
