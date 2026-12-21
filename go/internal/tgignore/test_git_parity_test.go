//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestGitParity — for many .tgignore contents the ignored files match git ls-files --ignored (skipped without git)
package tgignore

import (
	"fmt"
	"os/exec"
	"runtime"
	"testing"
)

func TestGitParity(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found; skipping git parity test")
	}
	if runtime.GOOS == "windows" {
		t.Skip("tree uses file names with trailing spaces")
	}
	for i, content := range gitCases() {
		content := content
		t.Run(fmt.Sprintf("%02d", i), func(t *testing.T) {
			checkGitParityCase(t, content)
		})
	}
}
