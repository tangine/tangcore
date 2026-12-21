//ff:func feature=tangdown type=util control=sequence
//ff:what GoMod — renders a throwaway module's go.mod pinned to the tangine and tangstd versions this checkout requires
package demomod

import (
	"os"
	"path/filepath"
)

// GoMod returns the go.mod text for a throwaway module named module: it
// requires the tangdown module (replaced by the checkout at repoRoot) and the
// tangine and tangstd modules at the versions repoRoot/go.mod requires — and,
// when that go.mod replaces either with a local directory, the same replace
// (moduleReplace), so a checkout built against an unreleased tangine or
// tangstd builds its generated code against it too.
func GoMod(module, repoRoot string) (string, error) {
	src, err := os.ReadFile(filepath.Join(repoRoot, "go.mod"))
	if err != nil {
		return "", err
	}
	tangineVer, err := moduleVersion(string(src), tangineModule)
	if err != nil {
		return "", err
	}
	stdVer, err := moduleVersion(string(src), tangstdModule)
	if err != nil {
		return "", err
	}
	return "module " + module + "\n\ngo 1.27.5\n\nrequire (\n" +
		"\t" + tangdownModule + " v0.0.0\n" +
		"\t" + tangineModule + " " + tangineVer + "\n" +
		"\t" + tangstdModule + " " + stdVer + "\n" +
		")\n\nreplace " + tangdownModule + " => " + repoRoot + "\n" +
		moduleReplace(string(src), tangineModule, repoRoot) +
		moduleReplace(string(src), tangstdModule, repoRoot), nil
}
