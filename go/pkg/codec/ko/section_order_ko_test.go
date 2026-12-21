//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestSectionOrderKo — known, unknown, duplicate, and out-of-order headers
package ko

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/tangine/tangcore/go/pkg/codec/scan"
)

func TestSectionOrderKo(t *testing.T) {
	first := map[tangine.SectionCode]int{tangine.SectionSubject: 1}
	cases := []struct {
		name string
		max  tangine.SectionCode
		want string
	}{
		{"사안", tangine.SectionSubject, ""},
		{"모름", tangine.SectionSubject, `t.md:7: unknown tangdown section: "모름"`},
		{"주제", tangine.SectionSubject, "t.md:7: duplicate tangdown:주제 section (first declared at line 1)"},
		{"정의", tangine.SectionCases, "t.md:7: tangdown:정의 appears out of order"},
	}
	for _, c := range cases {
		code, err := sectionOrderKo(scan.Section{Name: c.name, HeaderNo: 7}, first, c.max, "t.md")
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != c.want || (c.want == "" && code == 0) {
			t.Errorf("sectionOrderKo(%q) = %v, %q; want %q", c.name, code, got, c.want)
		}
	}
}
