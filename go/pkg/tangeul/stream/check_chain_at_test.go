//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestCheckChainAt — a full expansion passes; short chains, missing or wrong edges fail
package stream

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestCheckChainAt checks the chain head at index 1 of a case against its expansion.
func TestCheckChainAt(t *testing.T) {
	full := append([]ast.Supersede{{Superseder: "x", Superseded: "y"}}, expandChain([]string{"a", "b", "c"})...)
	wrong := append([]ast.Supersede(nil), full...)
	wrong[3] = ast.Supersede{Superseder: "c", Superseded: "b"}
	nested := append([]ast.Supersede(nil), full...)
	nested[2] = ast.Supersede{Superseder: "a", Superseded: "c", Chain: []string{"a", "c", "b"}}
	rows := []struct {
		name    string
		sups    []ast.Supersede
		wantErr bool
	}{
		{"full", full, false},
		{"short chain", []ast.Supersede{{}, {Superseder: "a", Superseded: "b", Chain: []string{"a", "b"}}}, true},
		{"missing edges", full[:3], true},
		{"wrong edge", wrong, true},
		{"chain on interior edge", nested, true},
	}
	for _, r := range rows {
		err := checkChainAt(&ast.Case{Name: "c", Supersedes: r.sups}, 1)
		if (err != nil) != r.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", r.name, err, r.wantErr)
		}
	}
}
