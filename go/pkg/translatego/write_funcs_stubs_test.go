//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what writeFuncsStubs — test helper: a go.work under a directory with stub modules listing the host functions its documents call, so the Funcs check can locate them
package translatego

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// writeFuncsStubs makes dir a Go workspace in which the Funcs check
// (gen.CheckFuncs) locates the host packages the documents under dir call:
// for each import path of stubs a stub module dir/stubs/<path> whose Funcs
// lists the given function names (kind and Usage unknown, so only the listing
// is checked), and a go.work (rewritten on every call) using those modules and
// mods, the directories (relative to dir) of the modules already there.
func writeFuncsStubs(t *testing.T, dir string, stubs map[string][]string, mods ...string) {
	t.Helper()
	uses := append([]string{}, mods...)
	for imp, names := range stubs {
		funcs := "package " + path.Base(imp) + "\n\nvar Funcs = map[string]any{\n"
		for _, n := range names {
			funcs += "\t\"" + n + "\": nil,\n"
		}
		files := map[string]string{"go.mod": "module " + imp + "\n\ngo 1.27.5\n", "funcs.go": funcs + "}\n"}
		for name, src := range files {
			p := filepath.Join(dir, "stubs", filepath.FromSlash(imp), name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		uses = append(uses, "./stubs/"+imp)
	}
	sort.Strings(uses)
	work := "go 1.27.5\n\nuse (\n\t" + strings.Join(uses, "\n\t") + "\n)\n"
	if err := os.WriteFile(filepath.Join(dir, "go.work"), []byte(work), 0o644); err != nil {
		t.Fatal(err)
	}
}
