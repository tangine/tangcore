//ff:func feature=tangdown type=parser control=sequence
//ff:what renderSubjectKo — render the Subject declaration (`이 문서는 `p` 의 `d` 이다`)
package ko

import "github.com/tangine/tangcore/go/pkg/tangeul/doc"

// renderSubjectKo renders the tangdown:주제 statement in its canonical form
// '이 문서는 `p` 의 `d` 이다' (의 spaced), from the package and document name
// ResolveStmt hands out for the Subject (doc.Subject).
func renderSubjectKo(s doc.Subject) string {
	return "이 문서는 `" + s.Package + "` 의 `" + s.Name + "` 이다"
}
