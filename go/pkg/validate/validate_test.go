//ff:func feature=tango type=validator control=sequence
//ff:what TestValidate — nil for a clean document, every violation joined otherwise
package validate

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestValidate(t *testing.T) {
	clean := &ast.Document{Package: "p", Subject: "t", Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "a"}}}}}
	if err := Validate(clean); err != nil {
		t.Fatalf("clean: %v", err)
	}
	bad := &ast.Document{Path: "x.geul", Subject: "", Cases: []ast.Case{{Name: "c"}, {Name: "c"}}}
	err := Validate(bad)
	if err == nil || !strings.Contains(err.Error(), `Subject "" is empty`) || !strings.Contains(err.Error(), `duplicate case name "c"`) {
		t.Fatalf("got %v", err)
	}
	execs := &ast.Document{Path: "e.md", Package: "p", Subject: "t",
		Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "a"}},
			Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Name: "f"}, Node: "a", Line: 3}}}},
		Provides: []ast.Endpoint{{Name: "p", Line: 4,
			Execs: []ast.Exec{{Kind: ast.UndoExec, Func: &ast.Ref{Name: "f"}, Node: "c", Line: 5}}}},
	}
	err = Validate(execs)
	if err == nil || !strings.Contains(err.Error(), `e.md:3: case "c": a case only judges`) ||
		!strings.Contains(err.Error(), `e.md:5: provides "p": undo statements are not accepted in a body`) {
		t.Fatalf("execs: got %v", err)
	}
}
