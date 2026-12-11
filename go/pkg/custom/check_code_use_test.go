//ff:func feature=custom type=test-helper control=iteration dimension=1
//ff:what checkCodeUse — 시험용: 손으로 쓴 Go 파일이 codes.yaml의 살아 있는 상수를 모두 쓰고 코드 꼴 문자열 리터럴을 쓰지 않는지 본다
package custom

import (
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// checkCodeUse checks that the codes the package can report are exactly
// the live codes of codes.yaml: every live constant is referenced in a
// hand-written Go file of dir (not _test.go, not _gen.go), and no string
// literal there has the shape of a code (scanCodeUse).
func checkCodeUse(infos []CodeInfo, dir string) []error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []error{err}
	}
	used := map[string]bool{}
	var errs []error
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_gen.go") {
			continue
		}
		errs = append(errs, scanCodeUse(fset, filepath.Join(dir, name), used)...)
	}
	for _, c := range infos {
		if !c.Retired && !used[c.Name] {
			errs = append(errs, fmt.Errorf("%s (%s) is live in codes.yaml but never used", c.Name, c.Code))
		}
	}
	return errs
}
