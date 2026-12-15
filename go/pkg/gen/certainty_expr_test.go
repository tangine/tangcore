//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestCertaintyExpr — tests certaintyExpr for all four Op branches on a verdict expression
package gen

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestCertaintyExpr(t *testing.T) {
	tests := []struct {
		name string
		op   string
		want string
	}{
		{"above", "above", "v > 1"},
		{"less than", "less than", "v < 1"},
		{"at most", "at most", "v <= 1"},
		{"at least (default)", "at least", "v >= 1"},
		{"unknown falls to default", "something else", "v >= 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &ast.Certainty{Op: tt.op, Percent: 100}
			got := certaintyExpr("v", c)
			if got != tt.want {
				t.Errorf("certaintyExpr(%q) = %q, want %q", tt.op, got, tt.want)
			}
		})
	}
}
