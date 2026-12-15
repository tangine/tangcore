//ff:func feature=tango type=util control=sequence
//ff:what TestRefRoot — alias for a qualified ref, the name for a local one
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestRefRoot(t *testing.T) {
	if got := refRoot(ast.Ref{Alias: "arm", Name: "place"}); got != "arm" {
		t.Fatalf("got %q", got)
	}
	if got := refRoot(ast.Ref{Name: "place"}); got != "place" {
		t.Fatalf("got %q", got)
	}
}
