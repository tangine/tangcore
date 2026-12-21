// Package inventory stands in for the host package shop/inventory that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package inventory

var Funcs = map[string]any{
	"hasStock":       nil,
	"isDiscontinued": nil,
	"reserve":        nil,
}
