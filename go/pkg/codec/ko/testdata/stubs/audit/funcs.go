// Package audit stands in for the host package at the logical path audit (github.com/tangine/tangcore/go/audit) that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package audit

var Funcs = map[string]any{
	"Log": nil,
}
