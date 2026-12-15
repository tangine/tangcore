//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestHeadItemsKo — 참조·주제·사안·업무 heads by pattern; S4 swapped 참조 and wrong particles are coded errors
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestHeadItemsKo(t *testing.T) {
	see, err := seeItemKo(scan.Item{Text: "`p` 는 `app/p` 에서 참조한다", No: 3}, "t.md")
	if err != nil || see.Alias != "p" || see.Package != "app/p" || see.Line != 3 {
		t.Errorf("see: %+v %v", see, err)
	}
	var a ast.Document
	if err := subjectItemKo(&a, scan.Item{Text: "이 문서는 `p`의 `x`이다"}, "t.md"); err != nil || a.Package != "p" || a.Subject != "x" {
		t.Errorf("subject: %q %q %v", a.Package, a.Subject, err)
	}
	if c, err := caseHeadKo(scan.Item{Text: "`C` 의 경우에"}, "t.md"); err != nil || c.Name != "C" {
		t.Errorf("case: %+v %v", c, err)
	}
	if ep, err := endpointHeadKo(scan.Item{Text: "`E`를 한다면"}, "t.md"); err != nil || ep.Name != "E" {
		t.Errorf("endpoint: %+v %v", ep, err)
	}
	cases := []struct {
		f    func(scan.Item, string) error
		text string
		code string
	}{
		{func(it scan.Item, p string) error { _, err := seeItemKo(it, p); return err }, "`app/p` 에서 `p` 를 참조한다", diag.CodeSyntax},
		{func(it scan.Item, p string) error { _, err := seeItemKo(it, p); return err }, "`p` 를 `app/p` 에서 참조한다", diag.CodeSyntax},
		{func(it scan.Item, p string) error { _, err := seeItemKo(it, p); return err }, "`p` 는 `app/p` 에서 가져온다", diag.CodeUnknownStatement},
		{func(it scan.Item, p string) error { _, err := seeItemKo(it, p); return err }, "`p 참조한다", diag.CodeSyntax},
		{func(it scan.Item, p string) error { return subjectItemKo(&ast.Document{}, it, p) }, "이 문서는 `x` `y` 이다", diag.CodeSyntax},
		{func(it scan.Item, p string) error { return subjectItemKo(&ast.Document{}, it, p) }, "이 문서는 `x` 이다", diag.CodeRemovedForm},
		{func(it scan.Item, p string) error { return subjectItemKo(&ast.Document{}, it, p) }, "이 문서는 `p` 의 `x` 다", diag.CodeUnknownStatement},
		{func(it scan.Item, p string) error { return subjectItemKo(&ast.Document{}, it, p) }, "\"x", diag.CodeSyntax},
		{func(it scan.Item, p string) error { _, err := caseHeadKo(it, p); return err }, "`C` 를 경우에", diag.CodeSyntax},
		{func(it scan.Item, p string) error { _, err := caseHeadKo(it, p); return err }, "{", diag.CodeSyntax},
		{func(it scan.Item, p string) error { _, err := endpointHeadKo(it, p); return err }, "`E` 는 한다면", diag.CodeSyntax},
		{func(it scan.Item, p string) error { _, err := endpointHeadKo(it, p); return err }, "[", diag.CodeSyntax},
	}
	for _, c := range cases {
		if err := c.f(scan.Item{Text: c.text, No: 1}, "t.md"); codeOfKo(err) != c.code {
			t.Errorf("%q: err = %v, want %s", c.text, err, c.code)
		}
	}
}
