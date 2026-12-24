//ff:func feature=custom type=parser control=selection
//ff:what dirScan.scanEntry — 항목 하나를 가른다: 숨김·.md·_test.go·testdata는 무시, _로 시작 TSP-005, 잘못된 폴더 이름 TSP-006, 폴더는 재귀, specs 배치면 internal 바로 아래 .go TSP-003, .go는 모으고, 그 밖의 파일은 otherFile
package custom

import (
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// scanEntry sorts entry e of folder dir (rel below the root, "" for the
// root itself). Hidden entries, testdata/ folders, .md notes and
// _test.go files are ignored, as the go tool and the Models layout do. A
// name starting with _ (the go tool would skip it) is TSP-005; a folder
// whose name is not an import path element is TSP-006; other folders are
// read as packages. In the specs layout a .go file directly in internal/
// has no package path (TSP-003); otherwise a .go file belongs to the
// folder's package. Any other file goes to otherFile.
func (s *dirScan) scanEntry(dir, rel string, e fs.DirEntry) {
	name := e.Name()
	p := filepath.Join(dir, name)
	at := diagnostic.Pos{File: p}
	switch {
	case strings.HasPrefix(name, "."), e.IsDir() && name == testdataDir:
	case strings.HasPrefix(name, "_"):
		s.diags = append(s.diags, newDiagnostic(at, CodeGoIgnored, "name "+name+" starts with _, so the go tool would ignore it"))
	case e.IsDir() && !folderPattern.MatchString(name):
		s.diags = append(s.diags, newDiagnostic(at, CodeFolderName, "folder name "+name+" is not a Go import path element"))
	case e.IsDir():
		s.children++
		pkgs, diags := readPackageDir(s.t, p, path.Join(rel, name))
		s.packages = append(s.packages, pkgs...)
		s.diags = append(s.diags, diags...)
	case filepath.Ext(name) == ".md":
	case filepath.Ext(name) == ".go" && rel == "" && s.t.layout:
		s.diags = append(s.diags, newDiagnostic(at, CodeRootFile, "Go file "+name+" sits directly in the internal folder; it belongs in internal/<path>/"+name))
	case strings.HasSuffix(name, "_test.go"):
	case filepath.Ext(name) == ".go":
		s.goFiles = append(s.goFiles, p)
	default:
		s.otherFile(p, name)
	}
}
