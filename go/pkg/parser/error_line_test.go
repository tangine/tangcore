//ff:func feature=tangdown type=parser control=sequence
//ff:what TestErrorLine — line of a lineError (also when wrapped), 0 for other errors
package parser

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorLine(t *testing.T) {
	if errorLine(fmt.Errorf("wrap: %w", errAt("f.md", 9, "TGP-000", "x"))) != 9 {
		t.Fatal("expected line 9")
	}
	if errorLine(errors.New("plain")) != 0 {
		t.Fatal("expected 0 for a plain error")
	}
}
