//ff:func feature=custom type=rule control=iteration dimension=1
//ff:what reachesHTTPStatus — follow package functions once even in recursive helpers.
package custom

func reachesHTTPStatus(name string, edges map[string][]string, status, seen map[string]bool) bool {
	if seen[name] {
		return false
	}
	seen[name] = true
	if status[name] {
		return true
	}
	for _, next := range edges[name] {
		if reachesHTTPStatus(next, edges, status, seen) {
			return true
		}
	}
	return false
}
