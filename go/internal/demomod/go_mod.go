//ff:func feature=tango type=util control=sequence
//ff:what GoMod — renders a throwaway module's go.mod pinned to the toulmin and tangostd versions this checkout requires
package demomod

import (
	"os"
	"path/filepath"
)

// GoMod returns the go.mod text for a throwaway module named module: it
// requires the tango module (replaced by the checkout at repoRoot) and the
// toulmin and tangostd modules at the versions repoRoot/go.mod requires — and,
// when that go.mod replaces either with a local directory, the same replace
// (moduleReplace), so a checkout built against an unreleased toulmin or
// tangostd builds its generated code against it too.
func GoMod(module, repoRoot string) (string, error) {
	src, err := os.ReadFile(filepath.Join(repoRoot, "go.mod"))
	if err != nil {
		return "", err
	}
	toulminVer, err := moduleVersion(string(src), toulminModule)
	if err != nil {
		return "", err
	}
	stdVer, err := moduleVersion(string(src), tangostdModule)
	if err != nil {
		return "", err
	}
	return "module " + module + "\n\ngo 1.27.4\n\nrequire (\n" +
		"\t" + tangoModule + " v0.0.0\n" +
		"\t" + toulminModule + " " + toulminVer + "\n" +
		"\t" + tangostdModule + " " + stdVer + "\n" +
		")\n\nreplace " + tangoModule + " => " + repoRoot + "\n" +
		moduleReplace(string(src), toulminModule, repoRoot) +
		moduleReplace(string(src), tangostdModule, repoRoot), nil
}
