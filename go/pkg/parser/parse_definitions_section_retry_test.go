//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseDefinitionsSectionRetry — a several-word unknown item is retried cut by cut and still reported
package parser

import "testing"

// TestParseDefinitionsSectionRetry gives parseDefinitionsSection an item of several
// unknown words, so trailOrMiss retries each cut through the section's parse.
func TestParseDefinitionsSectionRetry(t *testing.T) {
	got, err := parseDefinitionsSection(section{Lines: []string{"- bogus words here"}, LineOffset: 1}, "t.md")
	if err == nil || len(got) != 0 {
		t.Errorf("parseDefinitionsSection = %+v, %v; want an error and nothing parsed", got, err)
	}
}
