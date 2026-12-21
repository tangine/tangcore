//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestPercentNumberKo — a signed or fractional percent after 확신 is out of range; an integer percent or no number is not
package ko

import "testing"

func TestPercentNumberKo(t *testing.T) {
	cases := map[string]bool{
		"확신 7.5% 이상이면":  true,
		"확신 -5% 이상이면":   true,
		"확신 7.5 % 이상이면": true,
		"확신 75% 이상이면":   false,
		"확신 75 이상이면":    false,
		"확신 abc% 이상이면":  false,
		"확신 이상이면":       false,
		"확신":            false,
	}
	for in, want := range cases {
		toks, _ := tokenizeKo(in)
		if got := percentNumberKo(toks, 1); got != want {
			t.Errorf("percentNumberKo(%q) = %v, want %v", in, got, want)
		}
	}
}
