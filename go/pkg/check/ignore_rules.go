//ff:func feature=check type=command control=sequence
//ff:what ignoreRules — the compiled ignore patterns of a walk root: the defaults, then root/.tgignore (no parent directory is read)
package check

import (
	"path/filepath"

	"github.com/toulminhq/tangocore/go/internal/tgignore"
)

// ignoreRules compiles defaultIgnorePatterns followed by the lines of
// root/.tgignore — only that file, no parent directory's; when it is absent
// nothing beyond the defaults is ignored.
func ignoreRules(root string) tgignore.Rules {
	lines := append(defaultIgnorePatterns(), tgignore.Parse(filepath.Join(root, tgignore.FileName))...)
	return tgignore.Compile(lines)
}
