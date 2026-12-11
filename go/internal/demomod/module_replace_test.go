//ff:func feature=tango type=util control=iteration dimension=1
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
		{"replace " + toulminModule + " => example.com/fork v1.0.0\n", ""},
		{"replace " + toulminModule + " => example.com/fork\n", ""},
		{"replace " + toulminModule + " => /abs/toulmin/go\n", "replace " + toulminModule + " => /abs/toulmin/go\n"},
		{"replace " + toulminModule + " => ../toulmin/go\n", "replace " + toulminModule + " => " + filepath.Join(root, "../toulmin/go") + "\n"},
		{"replace " + tangostdModule + " => /abs/tangostd\n", ""},
	}
	for _, c := range cases {
		if got := moduleReplace(c.gomod, toulminModule, root); got != c.want {
			t.Errorf("moduleReplace(%q, toulmin) = %q, want %q", c.gomod, got, c.want)
		}
	}
}
