//ff:func feature=tangdown type=parser control=iteration dimension=2
//ff:what capsTextKo — test helper rendering pattern captures as sorted "name=text" pairs
package ko

import (
	"slices"
	"strings"
)

// capsTextKo renders captures as "name=text" pairs, names sorted and each
// name's tokens in source order.
func capsTextKo(caps map[string][]tokKo) string {
	var names, out []string
	for n := range caps {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		for _, tk := range caps[n] {
			out = append(out, n+"="+tk.Text)
		}
	}
	return strings.Join(out, " ")
}
