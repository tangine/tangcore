// Package payment stands in for the host package shop/payment that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package payment

var Funcs = map[string]any{
	"charge":        nil,
	"isCardBlocked": nil,
	"isValidMethod": nil,
}
