//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what checkGitParityCase — for one .tgignore content, the files ignored here and by git are the same
package tgignore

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
	patternFile := filepath.Join(base, ".tgignore")
	if out, err := exec.Command("git", "init", "-q", "--bare", gitDir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	writeGitParityTree(t, workTree)
	if err := os.WriteFile(patternFile, []byte(content+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	want := gitIgnoredFiles(t, gitDir, workTree, patternFile)
	got := walkIgnoredFiles(t, workTree, Parse(patternFile))
	for _, rel := range gitTree() {
		if got[rel] != want[rel] {
			t.Errorf(".tgignore %q, file %q: tgignore ignored=%v, git ignored=%v", content, rel, got[rel], want[rel])
		}
	}
}
