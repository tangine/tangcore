//ff:func feature=cli type=command control=sequence
//ff:what genGoEnv — points the go tool at the warm module cache only, for the Funcs check and builds of a writeGenTree module
package tangocli

import "testing"

// genGoEnv sets, for the rest of t, the environment the Funcs check (which
// loads Go packages through the go tool) and `go build` of a writeGenTree
// module need: -mod=mod with no proxy and no workspace, so they resolve from
// the module cache the checkout already warmed.
func genGoEnv(t *testing.T) {
	t.Helper()
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
}
