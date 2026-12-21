//ff:func feature=tangdown type=util control=sequence
//ff:what TestRulesIgnored — directory and glob patterns over compiled rules
package tgignore

import "testing"

func TestRulesIgnored(t *testing.T) {
	rules := Compile([]string{"vendor/", "*.log"})
	if !rules.Ignored("vendor", true) {
		t.Error("expected vendor/ to match vendor dir")
	}
	if !rules.Ignored("a/b.log", false) {
		t.Error("expected *.log to match a/b.log")
	}
	if rules.Ignored("a/main.go", false) {
		t.Error("expected main.go not to match any pattern")
	}
}
