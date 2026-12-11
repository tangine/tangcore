//ff:func feature=tango type=util control=iteration dimension=1
//ff:what TestCodesDocumented — every code constant has a row in DIAGNOSTICS.ko.md and every documented code is a constant
package diag

import (
	"os"
	"regexp"
	"testing"
)

func TestCodesDocumented(t *testing.T) {
	consts := codeConstants(t)
	if len(consts) == 0 {
		t.Fatal("no codes found")
	}
	doc, err := os.ReadFile("../../../DIAGNOSTICS.ko.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\| (TG[PVL]-\d{3}) \|`).FindAllStringSubmatch(string(doc), -1) {
		rows[m[1]] = true
		if !consts[m[1]] {
			t.Errorf("DIAGNOSTICS.ko.md documents %s, which no constant defines", m[1])
		}
	}
	for c := range consts {
		if !rows[c] {
			t.Errorf("code %s has no row in DIAGNOSTICS.ko.md", c)
		}
	}
}
