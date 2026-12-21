//ff:func feature=tangdown type=util control=iteration dimension=1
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
func codeConstants(t *testing.T) map[string]string {
	codeRe := regexp.MustCompile(`(Code\w+)\s+=\s+"(TG[PVL]-\d{3})"`)
	var all []byte
	files, _ := filepath.Glob("codes_*.go")
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, src...)
	}
	consts := map[string]string{}
	for _, m := range codeRe.FindAllStringSubmatch(string(all), -1) {
		if consts[m[2]] != "" {
			t.Errorf("code %s defined twice", m[2])
		}
		consts[m[2]] = m[1]
	}
	return consts
}
