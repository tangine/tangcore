//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what formatCyclePath — renders a cycle as "a" -> "b" -> "a"
package validate

import (
	"strconv"
	"strings"
)

// formatCyclePath renders a cycle's names, each quoted, joined by " -> ".
func formatCyclePath(cyc []string) string {
	parts := make([]string, len(cyc))
	for i, n := range cyc {
		parts[i] = strconv.Quote(n)
	}
	return strings.Join(parts, " -> ")
}
