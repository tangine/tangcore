//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestLocalePairsComplete — every live code of DIAGNOSTICS.ko.md has a KO/EN pair in TestLocalePairs, and every row names a live code
package tangocli

import (
	"os"
	"regexp"
	"testing"
)

// TestLocalePairsComplete reads the code table (DIAGNOSTICS.ko.md; a retired
// code's row starts with ~~ and is not live) and checks that every live code
// has at least one row of allLocalePairs with both editions (a KO-only row —
// 언어 고유 — does not count), and that every row names a live code.
func TestLocalePairsComplete(t *testing.T) {
	src, err := os.ReadFile("../../../DIAGNOSTICS.ko.md")
	if err != nil {
		t.Fatal(err)
	}
	live := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\| (TG[PVL]-\d{3}) \|`).FindAllStringSubmatch(string(src), -1) {
		live[m[1]] = true
	}
	paired := map[string]bool{}
	for _, r := range allLocalePairs() {
		if !live[r.code] {
			t.Errorf("row %s %s: not a live code of DIAGNOSTICS.ko.md", r.code, r.sub)
		}
		paired[r.code] = paired[r.code] || r.en != "" || r.enTree != nil
	}
	for code := range live {
		if !paired[code] {
			t.Errorf("%s: no KO/EN pair in TestLocalePairs", code)
		}
	}
}
