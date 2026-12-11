//ff:func feature=custom type=util control=iteration dimension=1
//ff:what paramNames — Usage 매개변수 목록의 이름만(순서대로, 없으면 nil)
package custom

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// paramNames returns the names of ps in order, nil when there are none.
func paramNames(ps []toulmin.Param) []string {
	var names []string
	for _, p := range ps {
		names = append(names, p.Name)
	}
	return names
}
