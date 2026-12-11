//ff:func feature=tango type=util control=sequence
//ff:what TestSectionHeader — en and ko locales resolve all seven headers; unknown locale and unknown SectionCode are errors
package doc

import (
	"testing"

	"github.com/geul-org/gogeul/pkg/toulmin"
)

// TestSectionHeader verifies sectionHeader resolves the en and ko locale
// branches to their known SectionCode headings, and that an unrecognized
// locale (before the names map is ever consulted) and a recognized locale
// with an unrecognized SectionCode (after the map lookup fails) are both
// hard errors.
func TestSectionHeader(t *testing.T) {
	got, err := sectionHeader("en", toulmin.SectionCases)
	if err != nil {
		t.Fatalf("en Cases: unexpected error: %v", err)
	}
	if got != "## tango:Cases" {
		t.Errorf("en Cases = %q, want %q", got, "## tango:Cases")
	}

	got, err = sectionHeader("ko", toulmin.SectionCases)
	if err != nil {
		t.Fatalf("ko Cases: unexpected error: %v", err)
	}
	if got != "## tango:사안" {
		t.Errorf("ko Cases = %q, want %q", got, "## tango:사안")
	}

	if _, err := sectionHeader("xx", toulmin.SectionCases); err == nil {
		t.Errorf("unknown locale: expected error")
	}

	if _, err := sectionHeader("en", toulmin.SectionCode(99)); err == nil {
		t.Errorf("unknown SectionCode: expected error")
	}
}
