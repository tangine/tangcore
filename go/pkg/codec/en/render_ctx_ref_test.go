//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestRenderCtxRef — key alone, key with sub, and keys with no surface form
package en

import "testing"

// TestRenderCtxRef covers every branch of renderCtxRef.
func TestRenderCtxRef(t *testing.T) {
	cases := []struct {
		key, sub, want string
		ok             bool
	}{
		{"k", "", `ctx["k"]`, true},
		{"k", "s", `ctx["k"]["s"]`, true},
		{"", "", "", false},
		{"k", `"`, "", false},
	}
	for _, c := range cases {
		got, err := renderCtxRef(c.key, c.sub)
		if got != c.want || (err == nil) != c.ok {
			t.Errorf("renderCtxRef(%q, %q) = %q, %v; want %q ok=%v", c.key, c.sub, got, err, c.want, c.ok)
		}
	}
}
