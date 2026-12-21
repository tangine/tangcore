//ff:func feature=tangdown type=util control=sequence
//ff:what TestCheckChains — every case is checked; a bad chain in a later case fails the document
package stream

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// TestCheckChains accepts a document of valid cases and rejects one whose
// second case holds a truncated chain; WriteDoc refuses the latter.
func TestCheckChains(t *testing.T) {
	chain := expandChain([]string{"a", "b", "c"})
	good := &ast.Document{Cases: []ast.Case{{}, {Supersedes: chain}}}
	if err := checkChains(good); err != nil {
		t.Fatalf("valid document: %v", err)
	}
	bad := &ast.Document{Cases: []ast.Case{{}, {Supersedes: chain[:1]}}}
	if err := checkChains(bad); err == nil {
		t.Fatal("truncated chain: want error")
	}
}
