//ff:func feature=custom type=parser control=iteration dimension=1
//ff:what scanEntries — 폴더 항목을 이름 순으로 scanEntry에 넘겨 dirScan에 모은다
package custom

import "io/fs"

// scanEntries sorts, for target t, every entry of folder dir (os.ReadDir gives name
// order) with scanEntry and returns what they gave.
func scanEntries(t target, dir, rel string, entries []fs.DirEntry) *dirScan {
	s := &dirScan{t: t}
	for _, e := range entries {
		s.scanEntry(dir, rel, e)
	}
	return s
}
