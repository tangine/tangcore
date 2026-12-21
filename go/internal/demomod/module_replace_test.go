//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestModuleReplace — absolute and relative directory replaces are kept (re-rooted); version replaces, other modules and absence yield ""
package demomod

import (
	"path/filepath"
	"testing"
)

// TestModuleReplace covers every branch of moduleReplace.
func TestModuleReplace(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "repo")
	cases := []struct{ gomod, want string }{
		{"module x\n", ""},
		{"replace other/mod => ../x\n", ""},
		{"replace " + tangineModule + " => example.com/fork v1.0.0\n", ""},
		{"replace " + tangineModule + " => example.com/fork\n", ""},
		{"replace " + tangineModule + " => /abs/tangine/go\n", "replace " + tangineModule + " => /abs/tangine/go\n"},
		{"replace " + tangineModule + " => ../tangine/go\n", "replace " + tangineModule + " => " + filepath.Join(root, "../tangine/go") + "\n"},
		{"replace " + tangstdModule + " => /abs/tangstd\n", ""},
	}
	for _, c := range cases {
		if got := moduleReplace(c.gomod, tangineModule, root); got != c.want {
			t.Errorf("moduleReplace(%q, tangine) = %q, want %q", c.gomod, got, c.want)
		}
	}
}
