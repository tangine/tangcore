//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what moduleReplace — the checkout's replace directive for a module, re-rooted for a throwaway module
package demomod

import (
	"path/filepath"
	"strings"
)

// moduleReplace returns the replace directive go.mod text gives module
// ("replace <module> => <dir>", single-line form), with a relative directory
// made absolute against repoRoot so it still points at the same checkout from
// a throwaway module elsewhere. It returns "" when go.mod has no such
// directive (the usual case: the module comes from the module cache) or the
// target is a module version rather than a directory.
func moduleReplace(gomod, module, repoRoot string) string {
	for _, line := range strings.Split(gomod, "\n") {
		fields := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line), "replace "))
		if len(fields) != 3 || fields[0] != module || fields[1] != "=>" {
			continue
		}
		target := fields[2]
		if !strings.HasPrefix(target, ".") && !filepath.IsAbs(target) {
			return ""
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(repoRoot, target)
		}
		return "replace " + module + " => " + target + "\n"
	}
	return ""
}
