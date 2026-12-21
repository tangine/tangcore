//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseConstValueBadLiteral — a broken literal before 'as' is an error
package parser

import "testing"

// TestParseConstValueBadLiteral covers parseConstValue's literal error when a
// spec reference follows.
func TestParseConstValueBadLiteral(t *testing.T) {
	if _, ref, err := parseConstValue("\"open as `config`.`Path`", "t.md", textAt{line: 1}); err == nil || ref != nil {
		t.Errorf("parseConstValue = %v, %v; want the literal error", ref, err)
	}
}
