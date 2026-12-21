//ff:func feature=tangdown type=parser control=selection
//ff:what seePathProblemKo — (KO twin of parser.seePathProblem) a See path written as a Go import path (a domain first element) and the logical path to write instead (TGP-026)
package ko

import (
	"fmt"
	"strings"
)

// seePathProblemKo reports whether the See path p is a Go import path rather
// than a language-neutral logical path (TANGEUL §References): its first
// element holds a "." (a domain, "github.com/…"), other than the relative
// "." and "..". The message names the logical path to write: tangstd and
// tangdown packages by their built-in prefix, anything else relative to the
// project root without the module path.
func seePathProblemKo(p string) (string, bool) {
	first, _, _ := strings.Cut(p, "/")
	if !strings.Contains(first, ".") || first == "." || first == ".." {
		return "", false
	}
	const std, tangdown = "github.com/tangine/tangstd/go/", "github.com/tangine/tangcore/go/pkg/"
	switch {
	case strings.HasPrefix(p, std):
		return fmt.Sprintf("see path %q is a Go import path; write the logical path %q", p, "tangstd/"+strings.TrimPrefix(p, std)), true
	case strings.HasPrefix(p, tangdown):
		return fmt.Sprintf("see path %q is a Go import path; write the logical path %q", p, "tangdown/"+strings.TrimPrefix(p, tangdown)), true
	}
	return fmt.Sprintf("see path %q is a Go import path; write the logical path relative to the project root, without the module path (\"internal/pay\" for \"<module>/internal/pay\")", p), true
}
