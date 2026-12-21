//ff:func feature=tangdown type=validator control=sequence
//ff:what TestValidateReferencesExport — nil for resolved references, one joined error otherwise
package validate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestValidateReferencesExport(t *testing.T) {
	if err := ValidateReferences(&ast.Document{}); err != nil {
		t.Fatalf("empty doc: %v", err)
	}
	doc := &ast.Document{Path: "d.md", Cases: []ast.Case{{Name: "c", Execs: []ast.Exec{{Kind: ast.RunExec, Case: "x", Node: "n", Line: 3}}}}}
	err := ValidateReferences(doc)
	want := "d.md:3: case \"c\": exec 'when' node \"n\" is not a registered node\nd.md:3: case \"c\": run target case \"x\" does not exist"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %s", err, want)
	}
}
