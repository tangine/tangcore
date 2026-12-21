//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseRulesSectionRetry — a several-word unknown item is retried cut by cut and still reported
package parser

import "testing"

// TestParseRulesSectionRetry gives parseRulesSection an item of several
// unknown words, so trailOrMiss retries each cut through the section's parse.
func TestParseRulesSectionRetry(t *testing.T) {
	got, err := parseRulesSection(section{Lines: []string{"- bogus words here"}, LineOffset: 1}, "t.md")
	if err == nil || len(got) != 0 {
		t.Errorf("parseRulesSection = %+v, %v; want an error and nothing parsed", got, err)
	}
}
