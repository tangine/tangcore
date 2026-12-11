//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestNewCheckCmd — tango check is a group of md and custom only: bare it prints its help (exit 0), any other argument, the old "tango check PATH" included, is an unknown command (exit 2)
package tangocli

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewCheckCmd(t *testing.T) {
	cmd := NewCheckCmd()
	var names []string
	for _, c := range cmd.Commands() {
		names = append(names, c.Name())
	}
	if got := strings.Join(names, " "); got != "custom md" {
		t.Errorf("subcommands = %q, want \"custom md\"", got)
	}

	var out, errOut bytes.Buffer
	if code := Execute([]string{"check"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Available Commands:") || errOut.String() != "" {
		t.Errorf("bare check: exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	assertExecute(t, []string{"check", "policy.md"}, 2, `unknown command "policy.md" for "tango check"`, true)
}
