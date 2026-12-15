//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestSectionOrderKo — known, unknown, duplicate, and out-of-order headers
package ko

import (
	"testing"

	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

func TestSectionOrderKo(t *testing.T) {
	first := map[toulmin.SectionCode]int{toulmin.SectionSubject: 1}
	cases := []struct {
		name string
		max  toulmin.SectionCode
		want string
	}{
		{"사안", toulmin.SectionSubject, ""},
		{"모름", toulmin.SectionSubject, `t.md:7: unknown tango section: "모름"`},
		{"주제", toulmin.SectionSubject, "t.md:7: duplicate tango:주제 section (first declared at line 1)"},
		{"정의", toulmin.SectionCases, "t.md:7: tango:정의 appears out of order"},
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
