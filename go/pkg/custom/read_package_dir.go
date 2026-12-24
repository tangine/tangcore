//ff:func feature=custom type=parser control=sequence
//ff:what readPackageDir — 폴더 하나를 읽어 항목을 가르고(하위 폴더는 재귀), 이 폴더의 패키지를 하위 패키지 앞에 둔다. 못 읽으면 TSP-001
package custom

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readPackageDir reads folder dir of target t, whose path below the root
// is rel ("" for the root itself). Its entries are sorted by scanEntries (sub-
// folders are read in turn); then finishDir turns the folder's own .go
// files into its package, which comes before the packages below it. A
// folder that cannot be read is TSP-001.
func readPackageDir(t target, dir, rel string) ([]Package, []diagnostic.Diagnostic) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, []diagnostic.Diagnostic{newDiagnostic(diagnostic.Pos{File: dir}, CodeRead, err.Error())}
	}
	s := scanEntries(t, dir, rel, entries)
	return finishDir(s, dir, rel)
}
