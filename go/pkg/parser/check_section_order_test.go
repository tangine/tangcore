//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestCheckSectionOrder — accepts ordered sections; rejects unknown, duplicate, and out-of-order ones at their header
package parser

import (
	"strings"
	"testing"
)

func TestCheckSectionOrder(t *testing.T) {
	sec := func(name string, line int) section { return section{Name: name, HeaderLine: line} }
	if err := checkSectionOrder([]section{sec("Subject", 1), sec("Cases", 4)}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, tc := range []struct {
		secs []section
		want string
	}{
		{[]section{sec("Foo", 2)}, "f.md:2: unknown tangdown section"},
		{[]section{sec("Rules", 2), sec("Rules", 5)}, "f.md:5: duplicate tangdown:Rules section (first declared at line 2)"},
		{[]section{sec("Cases", 2), sec("Rules", 5)}, "f.md:5: tangdown:Rules appears out of order"},
	} {
		if err := checkSectionOrder(tc.secs, "f.md"); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("expected %q, got %v", tc.want, err)
		}
	}
}
