//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestUnitValueKo — a number token in [0, 1] is the value; out of range or trailing text is TGP number error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/diag"
)

func TestUnitValueKo(t *testing.T) {
	cases := []struct {
		in   string
		v    float64
		code string
	}{
		{"0.5", 0.5, ""},
		{"1.5", 0, diag.CodeNumber},
		{"0.5x", 0.5, diag.CodeNumber},
	}
	for _, c := range cases {
		v, err := unitValueKo(tokKo{Kind: tkNumberKo, Text: c.in}, "가중치", 1, "t.md")
		if v != c.v || codeOfKo(err) != c.code {
			t.Errorf("unitValueKo(%q) = %g, %v; want %g, code %q", c.in, v, err, c.v, c.code)
		}
	}
}
