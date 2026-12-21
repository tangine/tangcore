//ff:func feature=check type=test-helper control=sequence
//ff:what runCLI — test the generated sibling CLI even if a test changes its working directory
package check

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var generatedCLI, _ = filepath.Abs("../../../../tangdown/artifacts/tangdown")

func runCLI(t *testing.T, args []string, stdout, stderr io.Writer) int {
	t.Helper()
	if _, err := os.Stat(generatedCLI); os.IsNotExist(err) {
		t.Skip("build tangdown/artifacts/tangdown to run CLI integration tests")
	}
	cmd := exec.Command(generatedCLI, args...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Run(); err != nil && cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode()
}
