//ff:func feature=tango type=parser control=sequence
//ff:what TestBareBlock — a {…} block without 'with' or 'into' is TGP-019; anything else is no error
package parser

import (
	"errors"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestBareBlock(t *testing.T) {
	if le := (*lineError)(nil); !errors.As(bareBlock(" {a: 1} when `C`", "t.md", 2), &le) || le.Code != diag.CodeArgBlock {
		t.Errorf("bare block: got %v, want TGP-019", le)
	}
	if err := bareBlock(" when `C`", "t.md", 2); err != nil {
		t.Errorf("no block: got %v, want nil", err)
	}
}
