// Package check stands in for the host package mail/check that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package check

var Funcs = map[string]any{
	"SourceLacksEmail": nil,
	"SpfPass":          nil,
}
