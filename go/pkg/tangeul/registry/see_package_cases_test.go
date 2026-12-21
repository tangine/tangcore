//ff:func feature=tangdown type=validator control=sequence
//ff:what TestSeePackageCases — a TANGDOWN package's case names per alias, nil and TGV-032 for an unreadable one, a Go alias left out
package registry

import (
	"errors"
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestSeePackageCases(t *testing.T) {
	lib := &tangdownPackage{Dir: "lib", Docs: []*packageDoc{{AST: &ast.Document{Cases: []ast.Case{{Name: "y"}}}}}}
	bad := &tangdownPackage{Dir: "bad", Err: errors.New("denied")}
	d := &packageDoc{Path: "app/a.md", Tangdown: map[string]*tangdownPackage{"lib": lib, "bad": bad}, AST: &ast.Document{Sees: []ast.See{
		{Alias: "gopkg", Package: "gopkg", Line: 3},
		{Alias: "bad", Package: "../bad", Line: 4},
		{Alias: "lib", Package: "../lib", Line: 5},
	}}}
	cases, out := seePackageCases(d)
	want := map[string]map[string]bool{"bad": nil, "lib": {"y": true}}
	if !reflect.DeepEqual(cases, want) {
		t.Fatalf("cases = %v, want %v", cases, want)
	}
	if len(out) != 1 || out[0].Code != diag.CodePackageLoad || out[0].Pos.Line != 4 {
		t.Fatalf("diags = %v", out)
	}
}
