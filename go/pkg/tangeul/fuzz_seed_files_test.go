//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what fuzzSeedFiles — add every file matching glob to a fuzz corpus as one seed each
package tangeul

import (
	"os"
	"path/filepath"
	"testing"
)

// fuzzSeedFiles adds the bytes of every file matching glob as a seed of f. A
// glob that matches nothing adds nothing; an unreadable match fails the test.
func fuzzSeedFiles(f *testing.F, glob string) {
	f.Helper()
	ms, err := filepath.Glob(glob)
	if err != nil {
		f.Fatalf("glob %s: %v", glob, err)
	}
	for _, m := range ms {
		b, err := os.ReadFile(m)
		if err != nil {
			f.Fatalf("read seed %s: %v", m, err)
		}
		f.Add(b)
	}
}
