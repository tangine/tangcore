//ff:func feature=tango type=parser control=selection
//ff:what seePathProblemKo — (KO twin of parser.seePathProblem) a See path written as a Go import path (a domain first element) and the logical path to write instead (TGP-026)
package ko

import (
	"fmt"
	"strings"
)

// seePathProblemKo reports whether the See path p is a Go import path rather
// than a language-neutral logical path (TANGEUL §References): its first
// element holds a "." (a domain, "github.com/…"), other than the relative
// "." and "..". The message names the logical path to write: tangostd and
// tango packages by their built-in prefix, anything else relative to the
// project root without the module path.
func seePathProblemKo(p string) (string, bool) {
	first, _, _ := strings.Cut(p, "/")
	if !strings.Contains(first, ".") || first == "." || first == ".." {
		return "", false
	}
	const std, tango = "github.com/toulminhq/tangostd/go/", "github.com/toulminhq/tangocore/go/pkg/"
	switch {
	case strings.HasPrefix(p, std):
		return fmt.Sprintf("see path %q is a Go import path; write the logical path %q", p, "tangostd/"+strings.TrimPrefix(p, std)), true
	case strings.HasPrefix(p, tango):
		return fmt.Sprintf("see path %q is a Go import path; write the logical path %q", p, "tango/"+strings.TrimPrefix(p, tango)), true
	}
	return fmt.Sprintf("see path %q is a Go import path; write the logical path relative to the project root, without the module path (\"internal/pay\" for \"<module>/internal/pay\")", p), true
}
