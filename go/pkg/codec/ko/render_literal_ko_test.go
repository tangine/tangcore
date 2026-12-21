//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestRenderLiteralKo — quote only when needed
package ko

import (
	"testing"
)

func TestRenderLiteralKo(t *testing.T) {
	cases := map[string]string{"VIP": "VIP", "VIP 고객": `"VIP 고객"`, "": `""`, "마을을": `"마을을"`}
	for in, want := range cases {
		if got := renderLiteralKo(in); got != want {
			t.Errorf("renderLiteralKo(%q) = %q, want %q", in, got, want)
		}
	}
}
