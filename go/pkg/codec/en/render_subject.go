//ff:func feature=tango type=parser control=sequence
//ff:what renderSubject — render the Subject declaration (`this document is `d` of `p``)
package en

import "github.com/toulminhq/tangocore/go/pkg/tangeul/doc"

// renderSubject renders the tango:Subject element back to its canonical form,
// "this document is `<document>` of `<package>`". The Subject statement is
// Line-less, so no line is involved.
func renderSubject(s doc.Subject) string {
	return "this document is `" + s.Name + "` of `" + s.Package + "`"
}
