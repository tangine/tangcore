//ff:func feature=tango type=codegen control=sequence
//ff:what loadExampleDoc — parse an EN or KO (`-ko.md`) example document and require it to validate
package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/ko"
	"github.com/toulminhq/tangocore/go/pkg/parser"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

// loadExampleDoc parses the example at path — with the KO codec when the file
// name ends in "-ko.md", otherwise the EN parser — and fails t unless the
// document also passes validate.Validate (only valid documents are gen input).
func loadExampleDoc(t *testing.T, path string) *ast.Document {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc *ast.Document
	if strings.HasSuffix(path, "-ko.md") {
		d, kerr := ko.KoCodec{}.Encode(src, path)
		err = kerr
		if d != nil {
			doc = d.AST
		}
	} else {
		doc, err = parser.ParseSource(string(src), path)
	}
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	if err := validate.Validate(doc); err != nil {
		t.Fatalf("validate %s: %v", path, err)
	}
	return doc
}
