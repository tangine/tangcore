//ff:func feature=tangdown type=util control=sequence
//ff:what TestMatchPattern_Glob — a directory-only rule does not match a file
package tgignore

import "testing"

func TestMatchPattern_Glob(t *testing.T) {
	rule, ok := compileIgnoreRule("*.go")
	if !ok {
		t.Fatal("compile *.go failed")
	}
	if !matchPattern(rule, []string{"test.go"}, false) {
		t.Error("expected *.go to match test.go")
	}
	if matchPattern(rule, []string{"test.txt"}, false) {
		t.Error("expected *.go not to match test.txt")
	}
	dir, _ := compileIgnoreRule("build/")
	if matchPattern(dir, []string{"build"}, false) {
		t.Error("expected build/ not to match a file")
	}
	if !matchPattern(dir, []string{"build"}, true) {
		t.Error("expected build/ to match a dir")
	}
}
