//ff:func feature=tango type=parser control=sequence
//ff:what subjectItemKo — match the 주제 statement '이 문서는 `p` 의 `d` 이다' against subjectPatKo
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// subjectItemKo matches the 주제 statement against subjectPatKo and sets on a
// the package name p and the document name d with their spans and the span of
// the statement (a is left as it is on an error). The removed one-name form
// 이 문서는 `x` 이다 (oldSubjectPatKo) is TGP-020 pointing to the new form.
func subjectItemKo(a *ast.Document, it scan.Item, path string) error {
	toks, err := stmtToksKo(it, path)
	if err != nil {
		return err
	}
	if caps, ok := matchPatternKo(subjectPatKo, toks); ok {
		a.Package, a.Subject = caps["pkg"][0].Parts[0], caps["name"][0].Parts[0]
		a.PackageSpan, a.SubjectNameSpan = tokSpanKo(it, caps["pkg"][0]), tokSpanKo(it, caps["name"][0])
		a.SubjectSpan.Line, a.SubjectSpan.Col, a.SubjectSpan.EndLine, a.SubjectSpan.EndCol = stmtPosKo(it)
		return nil
	}
	if caps, ok := matchPatternKo(oldSubjectPatKo, toks); ok {
		return errAtKo(path, it.No, diag.CodeRemovedForm, "the subject form '이 문서는 `%s` 이다' is no longer accepted; write '이 문서는 `패키지` 의 `%s` 이다'", caps["name"][0].Parts[0], caps["name"][0].Parts[0])
	}
	return formMissKo(toks, "이다", "이 문서는 `패키지` 의 `이름` 이다", it.No, path)
}
