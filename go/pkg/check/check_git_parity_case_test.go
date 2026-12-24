//ff:func feature=check type=test control=iteration dimension=1
//ff:what checkGitParityCase — for one .tgignore content, the files ignored here and by git are the same
package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func checkGitParityCase(t *testing.T, content string) {
	t.Helper()
	base := t.TempDir()
	gitDir := filepath.Join(base, "repo.git")
	workTree := filepath.Join(base, "tree")
	patternFile := filepath.Join(workTree, ignoreFileName)
	if out, err := exec.Command("git", "init", "-q", "--bare", gitDir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	writeGitParityTree(t, workTree)
	if err := os.WriteFile(patternFile, []byte(content+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	want := gitIgnoredFiles(t, gitDir, workTree, patternFile)
	got := walkIgnoredFiles(t, workTree)
	for _, rel := range gitTree() {
		if got[rel] != want[rel] {
			t.Errorf(".tgignore %q, file %q: ignored here=%v, git ignored=%v", content, rel, got[rel], want[rel])
		}
	}
}
