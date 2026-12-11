//ff:func feature=custom type=test-helper control=sequence
//ff:what equalDiagnostic — 시험용: 두 진단의 모든 필드가 같은가(Basis 때문에 ==를 쓸 수 없다)
package custom

import "slices"

// equalDiagnostic reports whether a and b have the same fields.
func equalDiagnostic(a, b Diagnostic) bool {
	return a.Pos == b.Pos && a.Phase == b.Phase && a.Level == b.Level && a.Code == b.Code &&
		a.Message == b.Message && a.Advice == b.Advice && slices.Equal(a.Basis, b.Basis)
}
