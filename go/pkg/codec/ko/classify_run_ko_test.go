//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestClassifyRunKo — a bare run becomes a number, a percent, or a word; a particle flush after a non-Hangul character is peeled
package ko

import (
	"testing"
)

func TestClassifyRunKo(t *testing.T) {
	cases := map[string]string{
		"650과":   "D:650 W:과",
		"VIP와":   "W:VIP W:와",
		"사과":     "W:사과",
		"은":      "W:은",
		"75%":    "P:75",
		"a%":     "W:a%",
		"-1.5e3": "D:-1.5e3",
		"abc":    "W:abc",
	}
	kinds := map[tokKindKo]string{tkWordKo: "W", tkNumberKo: "D", tkPercentKo: "P"}
	for in, want := range cases {
		got := ""
		for i, tk := range classifyRunKo(in) {
			got += map[bool]string{true: " ", false: ""}[i > 0] + kinds[tk.Kind] + ":" + tk.Text
		}
		if got != want {
			t.Errorf("classifyRunKo(%q) = %q, want %q", in, got, want)
		}
	}
}
