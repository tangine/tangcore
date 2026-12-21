// Package core stands in for the host package bank/core that the documents
// of this directory call: Funcs lists the functions they call (kind and
// Usage unknown), so tangdown's Funcs check can locate the package.
package core

var Funcs = map[string]any{
	"deposit":        nil,
	"hasBalance":     nil,
	"isFrozen":       nil,
	"isValidAccount": nil,
	"withdraw":       nil,
}
