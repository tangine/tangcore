//ff:type feature=cli type=model
//ff:what localePair — one row of TestLocalePairs: a fault written in the KO and the EN edition, the code both give, and where
package tangocli

// localePair is one sub-case of a diagnostic code (code, as DIAGNOSTICS.ko.md
// lists it): the same fault written once in Korean (ko) and once in English
// (en) — a document file (file, d.md when empty) checked by checkFile, or,
// with koTree/enTree, a directory of files checked by checkDir. noPath reads
// the document and checks it with its path cleared (a document a program
// made). Both must give the same set of codes, among them want ("" — none);
// koAt and enAt are where the first want diagnostic of each starts:
// "line:col" for a file, "path:line:col" for a directory (path relative to
// it). A row without en (nor enTree) is a sub-case only the Korean edition
// can write (sub says why — 언어 고유); its code must have pairs too.
type localePair struct {
	code, sub, want string
	file            string
	ko, en          string
	koTree, enTree  map[string]string
	noPath          bool
	koAt, enAt      string
}
