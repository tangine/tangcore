//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestModuleVersion — require lines (single and block form) yield the version; other modules and short lines yield an error
package demomod

import "testing"

// TestModuleVersion covers every branch of moduleVersion.
func TestModuleVersion(t *testing.T) {
	cases := []struct {
		gomod, want string
		ok          bool
	}{
		{"module x\n\nrequire " + tangineModule + " v0.9.1\n", "v0.9.1", true},
		{"require (\n\t" + tangineModule + " v1.2.3 // indirect\n)\n", "v1.2.3", true},
		{"module x\nrequire other/mod v1.0.0\n" + tangineModule + "\n", "", false},
	}
	for _, c := range cases {
		got, err := moduleVersion(c.gomod, tangineModule)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("moduleVersion(%q) = %q, %v; want %q ok=%v", c.gomod, got, err, c.want, c.ok)
		}
	}
}
