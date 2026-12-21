//ff:func feature=tangdown type=validator control=iteration dimension=1
//ff:what exceptionReachesSelf — test reachability through at least one attack
package validate

func exceptionReachesSelf(start string, edges map[string][]string) bool {
	seen := make(map[string]bool)
	pending := append([]string(nil), edges[start]...)
	for len(pending) > 0 {
		name := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if name == start {
			return true
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		pending = append(pending, edges[name]...)
	}
	return false
}
