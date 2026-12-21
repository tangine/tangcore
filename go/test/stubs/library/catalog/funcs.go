// Package catalog stands in for the host package library/catalog that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package catalog

var Funcs = map[string]any{
	"isLongTermMember": nil,
	"recordExists":     nil,
	"stampRenewal":     nil,
}
