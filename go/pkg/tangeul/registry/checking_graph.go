//ff:type feature=tangdown type=model
//ff:what checkingGraph — the case-to-case checking graph over every document a package check read
package registry

// checkingGraph is the `checking` composition graph across every document of
// every package a package check read. A case is keyed by its document's
// absolute path and its name (caseKey); Edges maps a case to the cases its
// nodes check, Vertices describes each case.
type checkingGraph struct {
	Edges    map[string][]string
	Vertices map[string]caseVertex
}
