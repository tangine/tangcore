//ff:func feature=custom type=test control=iteration dimension=1
//ff:what dirScan.scanEntry — 항목 종류마다(숨김·testdata·_·잘못된 폴더 이름·폴더·.md·internal 바로 아래 .go·_test.go·.go·그 밖) 무시·모음·진단이 맞다
package custom

import (
	"os"
	"testing"
)

func TestDirScanScanEntry(t *testing.T) {
	dir := writeTree(t, map[string]string{
		".hidden":       "",
		"testdata/x":    "",
		"_x.go":         "",
		"my pay/":       "",
		"sub/a.go":      "package sub\n",
		"n.md":          "",
		"a_test.go":     "",
		"a.go":          "",
		"x.txt":         "",
		"testdata.go/":  "",
		"README.MD.txt": "",
	})
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		rel     string
		name    string
		code    string
		goFiles int
		child   int
	}{
		{"p", ".hidden", "", 0, 0},
		{"p", "testdata", "", 0, 0},
		{"p", "_x.go", CodeGoIgnored, 0, 0},
		{"p", "my pay", CodeFolderName, 0, 0},
		{"p", "sub", "", 0, 1},
		{"p", "n.md", "", 0, 0},
		{"", "a.go", CodeRootFile, 0, 0},
		{"", "a_test.go", CodeRootFile, 0, 0},
		{"p", "a_test.go", "", 0, 0},
		{"p", "a.go", "", 1, 0},
		{"p", "x.txt", CodeStrayFile, 0, 0},
		{"p", "testdata.go", CodeEmptyPackage, 0, 1},
	}
	byName := map[string]os.DirEntry{}
	for _, e := range entries {
		byName[e.Name()] = e
	}
	for _, c := range cases {
		s := &dirScan{t: target{layout: true}}
		s.scanEntry(dir, c.rel, byName[c.name])
		code := ""
		if len(s.diags) > 0 {
			code = s.diags[0].Code
		}
		if code != c.code || len(s.goFiles) != c.goFiles || s.children != c.child {
			t.Errorf("%s (rel %q): code %q goFiles %d children %d, want %q %d %d", c.name, c.rel, code, len(s.goFiles), s.children, c.code, c.goFiles, c.child)
		}
	}
}
