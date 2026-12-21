//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what moduleVersion — finds the version a go.mod requires of a module
package demomod

import (
	"fmt"
	"strings"
)

// moduleVersion scans go.mod text for the require line of module and returns
// its version.
func moduleVersion(gomod, module string) (string, error) {
	for _, line := range strings.Split(gomod, "\n") {
		fields := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line), "require "))
		if len(fields) >= 2 && fields[0] == module {
			return fields[1], nil
		}
	}
	return "", fmt.Errorf("demomod: go.mod does not require %s", module)
}
