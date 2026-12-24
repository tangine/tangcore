//ff:func feature=check type=command control=sequence
//ff:what ignoreRules — the compiled ignore patterns of a walk root: the defaults, then root/.tgignore (no parent directory is read)
package check

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tangine/tangast/go/pkg/ignore"
)

// ignoreRules compiles defaultIgnorePatterns followed by the lines of
// root/.tgignore — only that file, no parent directory's; when it is absent
// or cannot be read nothing beyond the defaults is ignored.
func ignoreRules(root string) *ignore.Matcher {
	lines := defaultIgnorePatterns()
	if data, err := os.ReadFile(filepath.Join(root, ignoreFileName)); err == nil {
		lines = append(lines, string(data))
	}
	return ignore.Parse(strings.Join(lines, "\n"))
}
