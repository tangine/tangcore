//ff:func feature=tangdown type=util control=sequence
//ff:what TestModuleLine — the module directive is found among other lines; none is reported
package registry

import "testing"

func TestModuleLine(t *testing.T) {
	if got, ok := moduleLine([]byte("// c\n  module example.com/m  \ngo 1.22\n")); !ok || got != "example.com/m" {
		t.Fatalf("got %q, %v", got, ok)
	}
	if _, ok := moduleLine([]byte("go 1.22\n")); ok {
		t.Fatal("no module line")
	}
}
