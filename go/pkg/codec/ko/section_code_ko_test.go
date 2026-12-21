//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestSectionCodeKo — all seven canonical names map to their codebook SectionCode; unknown reports false
package ko

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

func TestSectionCodeKo(t *testing.T) {
	want := map[string]tangine.SectionCode{
		"Subject":     tangine.SectionSubject,
		"See":         tangine.SectionSee,
		"Definitions": tangine.SectionDefinitions,
		"Rules":       tangine.SectionRules,
		"Cases":       tangine.SectionCases,
		"Provides":    tangine.SectionProvides,
		"Internal":    tangine.SectionInternal,
	}
	for canon, code := range want {
		got, ok := sectionCodeKo(canon)
		if !ok || got != code {
			t.Errorf("sectionCodeKo(%q) = (%v, %v), want (%v, true)", canon, got, ok, code)
		}
	}

	if got, ok := sectionCodeKo("주제"); ok || got != 0 {
		t.Fatalf("sectionCodeKo(%q) = (%v, %v), want (0, false)", "주제", got, ok)
	}
}
