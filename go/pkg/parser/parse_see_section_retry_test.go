//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseSeeSectionRetry — a several-word unknown item is retried cut by cut and still reported
package parser

import "testing"

// TestParseSeeSectionRetry gives parseSeeSection an item of several
// unknown words, so trailOrMiss retries each cut through the section's parse.
func TestParseSeeSectionRetry(t *testing.T) {
	got, err := parseSeeSection(section{Lines: []string{"- bogus words here"}, LineOffset: 1}, "t.md")
	if err == nil || len(got) != 0 {
		t.Errorf("parseSeeSection = %+v, %v; want an error and nothing parsed", got, err)
	}
}
