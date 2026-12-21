//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what gitIgnoredFiles — the files git ls-files -o -i --exclude-from ignores
package tgignore

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
)

func gitIgnoredFiles(t *testing.T, gitDir string, workTree string, patternFile string) map[string]bool {
	t.Helper()
	cmd := exec.Command("git", "-c", "core.excludesFile=/dev/null", "-c", "core.ignorecase=false",
		"--git-dir="+gitDir, "--work-tree="+workTree,
		"ls-files", "-z", "--others", "--ignored", "--exclude-from="+patternFile)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	ignored := map[string]bool{}
	for _, f := range bytes.Split(out, []byte{0}) {
		if len(f) > 0 {
			ignored[string(f)] = true
		}
	}
	return ignored
}
