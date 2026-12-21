//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what stubSource — Go source of one stub host package declaring each used symbol with its kind's signature
package gen

import (
	"fmt"
	"sort"
	"strings"
)

// stubSource renders a stub package named name that declares every symbol in
// syms with the signature its kind requires of generated code, plus a trivial
// tangine.Spec implementation for Spec constructors.
func stubSource(name string, syms map[string]string) string {
	sig := map[string]string{
		"rule":   "func %s(ctx tangine.Context, backing tangine.Backing) (float64, any) { return -1, nil }\n",
		"holds":  "func %s(ctx tangine.Context, backing tangine.Backing) (float64, any) { return -1, nil }\n",
		"result": "func %s(ctx tangine.Context, backing tangine.Backing) (any, error) { return nil, nil }\n",
		"do":     "func %s(ctx tangine.Context, backing tangine.Backing) error { return nil }\n",
		"spec":   "func %s(v any) tangine.Spec { return stubSpec{} }\n",
	}
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\nimport %q\n\n", name, "github.com/tangine/tangine/go/pkg/tangine")
	b.WriteString("type stubSpec struct{}\n\nfunc (stubSpec) SpecName() string { return \"stub\" }\nfunc (stubSpec) Validate() error { return nil }\n\n")
	names := make([]string, 0, len(syms))
	for n := range syms {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(&b, sig[syms[n]], n)
	}
	return b.String()
}
