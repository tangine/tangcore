//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestFileDefItemKo — a file definition needs its form, one non-empty quoted path, and no child fields
package ko

import (
	"errors"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestFileDefItemKo(t *testing.T) {
	kids := []scan.Item{{Text: "`a` 를 가진다, 타입 string", No: 2}}
	cases := []struct {
		in       string
		children []scan.Item
		file     string
		code     string
	}{
		{"`x` 는 `l` 을 \"./x.json\" 파일에서 읽는다", nil, "./x.json", ""},
		{"`x` 는 `l` 을 파일에서 읽는다", nil, "", diag.CodeDefinitionValue},
		{"`x` 는 `l` 을 \"\" 파일에서 읽는다", nil, "", diag.CodeDefinitionValue},
		{"`x` 는 `l` 을 \"./x.json\" 파일에서 읽는다", kids, "", diag.CodeNoNestedItems},
		{"`x` 는 \"./x.json\" 파일에서 읽는다", nil, "", diag.CodeSyntax},
	}
	for _, c := range cases {
		toks, _ := tokenizeKo(c.in)
		d, err := fileDefItemKo(scan.Item{Text: c.in, No: 1, Children: c.children}, toks, nil, "t.md")
		if codeOfKo(err) != c.code || d.FilePath != c.file {
			t.Errorf("fileDefItemKo(%q) = %+v, %v; want path %q, code %q", c.in, d, err, c.file, c.code)
		}
		if err == nil && (d.Name != "x" || d.LoadType != "l" || d.Kind != ast.FileSpecDef) {
			t.Errorf("fileDefItemKo(%q) = %+v, want x loaded by l", c.in, d)
		}
	}
	tokErr := errors.New("tokenize")
	if _, err := fileDefItemKo(scan.Item{Text: "`x", No: 1}, nil, tokErr, "t.md"); err != tokErr {
		t.Errorf("fileDefItemKo(tokErr) err = %v, want the tokenize error", err)
	}
}
