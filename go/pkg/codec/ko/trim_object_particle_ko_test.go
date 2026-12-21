//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestTrimObjectParticleKo — attached 을/를 is stripped; a bare particle or none is left alone
package ko

import "testing"

// TestTrimObjectParticleKo checks that trimObjectParticleKo strips an attached
// 을/를 only when something remains before it.
func TestTrimObjectParticleKo(t *testing.T) {
	for in, want := range map[string]string{"total을": "total", "합계를": "합계"} {
		if got, ok := trimObjectParticleKo(in); !ok || got != want {
			t.Errorf("%q = %q, %v", in, got, ok)
		}
	}
	for _, in := range []string{"total", "을", "를"} {
		if _, ok := trimObjectParticleKo(in); ok {
			t.Errorf("%q: expected no strip", in)
		}
	}
}
