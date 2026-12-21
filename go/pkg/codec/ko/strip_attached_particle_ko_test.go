//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestStripAttachedParticleKo — attached particles stripped after non-Hangul, or after Hangul with a matching batchim when allowed
package ko

import (
	"testing"
)

func TestStripAttachedParticleKo(t *testing.T) {
	cases := []struct {
		s, batchim, open string
		hangulOK         bool
		want             string
	}{
		{"마을을", "을", "를", true, "마을"},
		{"나를", "을", "를", true, "나"},
		{"마을를", "을", "를", true, "마을를"},
		{"VIP와", "과", "와", false, "VIP"},
		{"사과", "과", "와", false, "사과"},
		{"을", "을", "를", true, "을"},
		{"abc", "을", "를", true, "abc"},
	}
	for _, c := range cases {
		if got := stripAttachedParticleKo(c.s, c.batchim, c.open, c.hangulOK); got != c.want {
			t.Errorf("stripAttachedParticleKo(%q, %q, %q, %v) = %q, want %q", c.s, c.batchim, c.open, c.hangulOK, got, c.want)
		}
	}
}
