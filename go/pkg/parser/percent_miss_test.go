//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestPercentMiss — a signed percent is TGP-016; anything else after the operator is a missing percent (TGP-014)
package parser

import (
	"errors"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
)

func TestPercentMiss(t *testing.T) {
	cases := map[string]string{
		"-5% certain": diag.CodeNumber,
		"+5% certain": diag.CodeNumber,
		"% certain":   diag.CodeSyntax,
		"-":           diag.CodeSyntax,
	}
	for in, want := range cases {
		if le := (*lineError)(nil); !errors.As(percentMiss(in, "t.md", 1), &le) || le.Code != want {
			t.Errorf("percentMiss(%q) = %v, want %s", in, le, want)
		}
	}
}
