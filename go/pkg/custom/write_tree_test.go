//ff:func feature=custom type=test-helper control=iteration dimension=1
//ff:what writeTree — 시험용: 경로→내용 맵을 임시 폴더에 쓴다(경로가 /로 끝나면 빈 폴더)
package custom

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTree writes files (slash paths relative to a new temporary
// folder) and returns that folder. A path ending in / is an empty folder.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		folder := strings.HasSuffix(name, "/")
		parent := filepath.Dir(p)
		if folder {
			parent = p
		}
		if err := os.MkdirAll(parent, 0o755); err != nil || !folder && os.WriteFile(p, []byte(body), 0o644) != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}
	return dir
}
