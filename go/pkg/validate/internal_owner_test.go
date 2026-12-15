//ff:func feature=tango type=util control=sequence
//ff:what TestInternalOwner — internalOwner formats the `internal line N` prefix
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestInternalOwner checks the prefix for an internal trigger's line.
func TestInternalOwner(t *testing.T) {
	if got := internalOwner(ast.Internal{Line: 12}); got != "internal line 12" {
		t.Errorf("internalOwner = %q", got)
	}
}
