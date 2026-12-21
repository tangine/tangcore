//ff:func feature=tangdown type=codegen control=sequence
//ff:what internalFuncName — builds a unique unexported name for an on-event handler (on<Doc><Event><idx>)
package gen

import "fmt"

// internalFuncName builds a unique unexported name for an Internal "on"
// event handler: "<kind><PascalDocSeed><idx>", PascalDocSeed being the
// exported identifier of the document name subject followed by seed (the
// event), with the Internal's document index always appended so a blank or
// repeated seed never collides within the document; the document name keeps
// the handlers of the documents of one package apart (TGV-031).
func internalFuncName(kind, subject, seed string, idx int) string {
	ident := goIdentExported(subject + " " + seed)
	if ident == "" || ident == "_" {
		return fmt.Sprintf("%s%d", kind, idx)
	}
	return fmt.Sprintf("%s%s%d", kind, ident, idx)
}
