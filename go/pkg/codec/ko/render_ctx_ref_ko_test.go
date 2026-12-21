//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestRenderCtxRefKo — key alone, key with sub, and keys with no surface form
package ko

import "testing"

// TestRenderCtxRefKo covers every branch of renderCtxRefKo.
func TestRenderCtxRefKo(t *testing.T) {
	cases := []struct {
		key, sub, want string
		ok             bool
	}{
		{"k", "", `맥락["k"]`, true},
		{"k", "s", `맥락["k"]["s"]`, true},
		{"", "", "", false},
		{"k", `"`, "", false},
	}
	for _, c := range cases {
		got, err := renderCtxRefKo(c.key, c.sub)
		if got != c.want || (err == nil) != c.ok {
			t.Errorf("renderCtxRefKo(%q, %q) = %q, %v; want %q ok=%v", c.key, c.sub, got, err, c.want, c.ok)
		}
	}
}
