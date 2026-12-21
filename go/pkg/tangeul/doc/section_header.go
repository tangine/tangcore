//ff:func feature=tangdown type=util control=selection
//ff:what sectionHeader — the `## tangdown:<name>` heading line for a locale and SectionCode
package doc

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// sectionHeader returns the mode-2 section heading line for the given locale and
// SectionCode. The markdown skeleton is the core renderer's concern (README
// contract §3); the heading keyword is locale specific (EN `Cases` <-> KO `사안`,
// files/TANGDOWN문법v0.3-한국어.md §일곱 섹션). An unknown locale or section is an error.
func sectionHeader(locale string, sec tangine.SectionCode) (string, error) {
	var names map[tangine.SectionCode]string
	switch locale {
	case "en":
		names = map[tangine.SectionCode]string{
			tangine.SectionSubject:     "Subject",
			tangine.SectionSee:         "See",
			tangine.SectionDefinitions: "Definitions",
			tangine.SectionRules:       "Rules",
			tangine.SectionCases:       "Cases",
			tangine.SectionProvides:    "Provides",
			tangine.SectionInternal:    "Internal",
		}
	case "ko":
		names = map[tangine.SectionCode]string{
			tangine.SectionSubject:     "주제",
			tangine.SectionSee:         "참조",
			tangine.SectionDefinitions: "정의",
			tangine.SectionRules:       "규칙",
			tangine.SectionCases:       "사안",
			tangine.SectionProvides:    "업무",
			tangine.SectionInternal:    "내부",
		}
	default:
		return "", fmt.Errorf("tangeul/doc: no section headers for locale %q", locale)
	}
	name, ok := names[sec]
	if !ok {
		return "", fmt.Errorf("tangeul/doc: unknown SectionCode %d for locale %q", uint16(sec), locale)
	}
	return "## tangdown:" + name, nil
}
