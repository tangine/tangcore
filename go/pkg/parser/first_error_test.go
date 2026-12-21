//ff:func feature=tangdown type=parser control=sequence
//ff:what TestFirstError — nil for no errors, the first error otherwise
package parser

import (
	"errors"
	"testing"
)

func TestFirstError(t *testing.T) {
	if firstError(nil) != nil {
		t.Fatal("expected nil for no errors")
	}
	a, b := errors.New("a"), errors.New("b")
	if firstError([]error{a, b}) != a {
		t.Fatal("expected the first error")
	}
}
