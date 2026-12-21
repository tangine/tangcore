//ff:func feature=tangdown type=parser control=sequence
//ff:what TestErrorListError — joins diagnostics one per line
package parser

import (
	"errors"
	"testing"
)

func TestErrorListError(t *testing.T) {
	l := &errorList{errs: []error{errors.New("a"), errors.New("b")}}
	if l.Error() != "a\nb" {
		t.Fatalf("unexpected %q", l.Error())
	}
}
