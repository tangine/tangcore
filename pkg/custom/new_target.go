//ff:func feature=custom type=util control=sequence
//ff:what newTarget — PATH에서 읽을 루트 폴더와 target을 정한다(specs 폴더면 internal/, 가장 가까운 go.mod의 module로 std 여부)
package custom

import (
	"path/filepath"
	"strings"
)

// newTarget returns the folder ParseDir reads for path and what it is
// (target): the specs layout when path is a specs folder or its internal
// folder (internalRoot), std when the nearest go.mod above the root
// declares tangostdModule or a module below it (no flag decides it).
// ok is false for a specs folder without internal/: no user code.
func newTarget(path string) (root string, t target, ok bool) {
	root, specs, layout := internalRoot(path)
	if specs && !isDir(root) {
		return root, target{}, false
	}
	t = target{layout: layout}
	abs, err := filepath.Abs(root)
	if err != nil {
		return root, t, true
	}
	module, modDir := findModule(abs)
	t.module = module
	t.std = module == tangostdModule || strings.HasPrefix(module, tangostdModule+"/")
	if rel, err := filepath.Rel(modDir, abs); err == nil && module != "" && rel != "." {
		t.modRel = filepath.ToSlash(rel)
	}
	return root, t, true
}
