//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestASTJSONPositions — parsed KO and EN documents keep every position through an AST JSON round trip, and a position-less AST writes no position keys
package tangocli

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/registry"
)

// TestASTJSONPositions reads writeGenTree's English shop/order.md and Korean
// shop/payment.md (registry.ReadDocument), marshals each AST to JSON and back,
// and wants the very same AST — positions included — with the subject and
// statement positions filled. An AST without positions (what a .geul gives)
// marshals with no position key at all, so its JSON is what it was before
// positions existed.
func TestASTJSONPositions(t *testing.T) {
	root := writeGenTree(t, false)
	for _, name := range []string{"order.md", "payment.md"} {
		doc, diags := registry.ReadDocument(filepath.Join(root, "shop", name))
		if doc == nil || doc.SubjectSpan.Line == 0 || doc.Cases[0].Col == 0 || doc.Cases[0].NameSpan.Col == 0 {
			t.Fatalf("%s: %v, %v; want a parsed document with positions", name, doc, diags)
		}
		b, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		var back ast.Document
		if err := json.Unmarshal(b, &back); err != nil || !reflect.DeepEqual(&back, doc) {
			t.Errorf("%s: JSON round trip changed the AST (%v):\n%s", name, err, b)
		}
	}
	b, err := json.Marshal(ast.Document{Subject: "s", Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "n", Using: &ast.Ref{Name: "f"}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"col", "endLine", "endCol", "Span", `"span"`} {
		if strings.Contains(string(b), key) {
			t.Errorf("position-less AST JSON has %q: %s", key, b)
		}
	}
}
