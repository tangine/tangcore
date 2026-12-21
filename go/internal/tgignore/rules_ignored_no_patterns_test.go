//ff:func feature=tangdown type=util control=sequence
//ff:what TestRulesIgnored_NoPatterns — no rules ignore nothing
package tgignore

import "testing"

func TestRulesIgnored_NoPatterns(t *testing.T) {
	if Rules(nil).Ignored("src/main.go", false) {
		t.Error("expected false with no patterns")
	}
}
