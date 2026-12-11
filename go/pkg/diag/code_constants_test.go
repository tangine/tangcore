//ff:func feature=tango type=util control=iteration dimension=1
//ff:what codeConstants — the TG[PVL]-NNN codes defined in this package's codes_*.go files, with duplicates reported
package diag

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// codeConstants reads codes_*.go and returns every quoted TG[PVL]-NNN code in
// them, failing t when a code is defined twice or a file cannot be read.
func codeConstants(t *testing.T) map[string]bool {
	codeRe := regexp.MustCompile(`"(TG[PVL]-\d{3})"`)
	var all []byte
	files, _ := filepath.Glob("codes_*.go")
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, src...)
	}
	consts := map[string]bool{}
	for _, m := range codeRe.FindAllStringSubmatch(string(all), -1) {
		if consts[m[1]] {
			t.Errorf("code %s defined twice", m[1])
		}
		consts[m[1]] = true
	}
	return consts
}
