//ff:func feature=tango type=util control=sequence
//ff:what TestNewMultiError — tests newMultiError for empty-slice-nil and non-empty-wrap branches
package validate

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestNewMultiError(t *testing.T) {
	t.Run("Empty", func(t *testing.T) {
		if err := newMultiError(nil); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
		if err := newMultiError([]error{}); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})

	t.Run("NonEmpty", func(t *testing.T) {
		errs := []error{errAt("a.md", ast.Span{Line: 1}, "TGV-000", "boom")}
		err := newMultiError(errs)
		if err == nil {
			t.Fatal("expected non-nil error")
		}
		l, ok := err.(diag.List)
		if !ok {
			t.Fatalf("expected diag.List, got %T", err)
		}
		if len(l) != 1 || l[0].Error() != "a.md:1: boom" {
			t.Fatalf("expected wrapped errs to match input, got %v", l)
		}
	})
}
